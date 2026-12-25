package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"

	"github.com/fjnkt98/tasks/internal/apps"
	"github.com/fjnkt98/tasks/internal/schema"
)

type client struct {
	http *http.Client
	base string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "verify-task-isolation: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("ok: a signed-in user cannot read or change another user's task")
}

func run() error {
	if err := checkTaskSQLScopesUser(); err != nil {
		return err
	}

	dir, err := os.MkdirTemp("", "tasks-isolation-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	db, err := openDB(filepath.Join(dir, "check.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	server := httptest.NewServer(apps.NewHandler(db))
	defer server.Close()

	alice, err := newClient(server.URL)
	if err != nil {
		return err
	}
	bob, err := newClient(server.URL)
	if err != nil {
		return err
	}

	if err := alice.signupAndSignin("alice", "password"); err != nil {
		return fmt.Errorf("alice auth: %w", err)
	}
	if err := bob.signupAndSignin("bob", "password"); err != nil {
		return fmt.Errorf("bob auth: %w", err)
	}

	if err := alice.createTask("alice-secret"); err != nil {
		return err
	}

	var taskID int
	var ownerID int
	if err := db.QueryRow(`SELECT id, user_id FROM tasks WHERE title = ?`, "alice-secret").Scan(&taskID, &ownerID); err != nil {
		return fmt.Errorf("load alice task: %w", err)
	}

	cases := []struct {
		name   string
		method string
		path   string
		form   url.Values
	}{
		{name: "show", method: http.MethodGet, path: fmt.Sprintf("/tasks/%d", taskID)},
		{name: "edit", method: http.MethodGet, path: fmt.Sprintf("/tasks/%d/edit", taskID)},
		{name: "title", method: http.MethodPut, path: fmt.Sprintf("/tasks/%d/title", taskID), form: url.Values{"title": []string{"stolen"}}},
		{name: "status", method: http.MethodPut, path: fmt.Sprintf("/tasks/%d/status", taskID), form: url.Values{"status": []string{"done"}}},
		{name: "delete", method: http.MethodDelete, path: fmt.Sprintf("/tasks/%d", taskID)},
		{name: "list", method: http.MethodGet, path: "/tasks"},
	}

	for _, tc := range cases {
		body, status, err := bob.do(tc.method, tc.path, tc.form)
		if err != nil {
			return fmt.Errorf("%s: %w", tc.name, err)
		}
		if strings.Contains(body, "alice-secret") {
			return fmt.Errorf("%s: bob saw alice-secret (status %d)", tc.name, status)
		}

		var title, statusValue string
		err = db.QueryRow(`SELECT title, status FROM tasks WHERE id = ?`, taskID).Scan(&title, &statusValue)
		if err != nil {
			return fmt.Errorf("%s: alice task missing after bob %s: %w", tc.name, tc.method, err)
		}
		if title != "alice-secret" || statusValue != "created" {
			return fmt.Errorf("%s: alice task changed to title=%q status=%q", tc.name, title, statusValue)
		}
	}

	aliceBody, _, err := alice.do(http.MethodGet, "/tasks", nil)
	if err != nil {
		return err
	}
	if !strings.Contains(aliceBody, "alice-secret") {
		return fmt.Errorf("alice lost her own task")
	}
	return nil
}

func checkTaskSQLScopesUser() error {
	src, err := os.ReadFile("internal/repositories/task.go")
	if err != nil {
		return fmt.Errorf("read task repository: %w", err)
	}
	text := string(src)
	needles := []string{
		"SELECT id, title, status FROM tasks WHERE user_id = ? AND id = ?",
		"UPDATE tasks SET title = ?, status = ?, updated_at = UNIXEPOCH() WHERE user_id = ? AND id = ?",
		"DELETE FROM tasks WHERE user_id = ? AND id = ?",
		"SELECT id, title, status FROM tasks WHERE user_id = ? ORDER BY status ASC, id DESC LIMIT ? OFFSET ?",
		"SELECT id, title, status FROM tasks WHERE user_id = ? AND status = ? ORDER BY status ASC, id DESC LIMIT ? OFFSET ?",
	}
	for _, needle := range needles {
		if !strings.Contains(text, needle) {
			return fmt.Errorf("task query is no longer scoped by user_id: %s", needle)
		}
	}
	return nil
}

func openDB(path string) (*sql.DB, error) {
	cmd := exec.Command("sqlite3def", path, "--apply")
	cmd.Stdin = bytes.NewReader(schema.Schema)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("sqlite3def: %w\n%s", err, out)
	}
	db, err := sql.Open("sqlite3", fmt.Sprintf("file:%s?_fk=1", path))
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func newClient(base string) (*client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &client{
		http: &http.Client{
			Jar: jar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		base: base,
	}, nil
}

func (c *client) signupAndSignin(username, password string) error {
	if _, _, err := c.do(http.MethodPost, "/account/signup", url.Values{
		"username":         []string{username},
		"password":         []string{password},
		"confirm-password": []string{password},
	}); err != nil {
		return err
	}
	_, status, err := c.do(http.MethodPost, "/account/signin", url.Values{
		"username": []string{username},
		"password": []string{password},
	})
	if err != nil {
		return err
	}
	if status != http.StatusSeeOther {
		return fmt.Errorf("signin status %d", status)
	}
	return nil
}

func (c *client) createTask(title string) error {
	_, status, err := c.do(http.MethodPost, "/tasks", url.Values{
		"title":  []string{title},
		"status": []string{"created"},
	})
	if err != nil {
		return err
	}
	if status != http.StatusCreated {
		return fmt.Errorf("create status %d", status)
	}
	return nil
}

func (c *client) do(method, path string, form url.Values) (string, int, error) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		return "", 0, err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		return "", 0, err
	}
	return string(b), res.StatusCode, nil
}
