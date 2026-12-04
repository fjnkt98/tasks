package domain

import (
	"fmt"
	"strings"
	"time"
)

type TaskStatus string

const (
	TaskStatusCreated TaskStatus = "created"
	TaskStatusDone    TaskStatus = "done"
)

func ParseTaskStatus(s string) (TaskStatus, error) {
	switch TaskStatus(s) {
	case TaskStatusCreated, TaskStatusDone:
		return TaskStatus(s), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidTaskStatus, s)
	}
}

type Task struct {
	id     int
	user   *User
	title  string
	status TaskStatus
}

func NewTask(id int, user *User, title string, status TaskStatus) (Task, error) {
	if user == nil {
		return Task{}, ErrTaskUserRequired
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTaskTitle
	}
	if _, err := ParseTaskStatus(string(status)); err != nil {
		return Task{}, err
	}
	return Task{
		id:     id,
		user:   user,
		title:  title,
		status: status,
	}, nil
}

func (t Task) ID() int            { return t.id }
func (t Task) User() *User        { return t.user }
func (t Task) Title() string      { return t.title }
func (t Task) Status() TaskStatus { return t.status }

func (t Task) WithTitle(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTaskTitle
	}
	t.title = title
	return t, nil
}

func (t Task) WithStatus(status TaskStatus) (Task, error) {
	if _, err := ParseTaskStatus(string(status)); err != nil {
		return Task{}, err
	}
	t.status = status
	return t, nil
}

func (t Task) ChangeTitle(title string) (Task, Activity, error) {
	next, err := t.WithTitle(title)
	if err != nil {
		return Task{}, Activity{}, err
	}
	event, err := next.TitleUpdatedActivity()
	if err != nil {
		return Task{}, Activity{}, err
	}
	return next, event, nil
}

func (t Task) ChangeStatus(status string) (Task, Activity, error) {
	st, err := ParseTaskStatus(status)
	if err != nil {
		return Task{}, Activity{}, err
	}
	next, err := t.WithStatus(st)
	if err != nil {
		return Task{}, Activity{}, err
	}
	event, err := next.StatusUpdatedActivity()
	if err != nil {
		return Task{}, Activity{}, err
	}
	return next, event, nil
}

func (t Task) AddedActivity() (Activity, error) {
	return NewActivity(
		t.user,
		ActivityKindTask,
		fmt.Sprintf("add task %d, title: %q", t.id, t.title),
		time.Time{},
	)
}

func (t Task) TitleUpdatedActivity() (Activity, error) {
	return NewActivity(
		t.user,
		ActivityKindTask,
		fmt.Sprintf("edit task %d, title: %q", t.id, t.title),
		time.Time{},
	)
}

func (t Task) StatusUpdatedActivity() (Activity, error) {
	action := "done"
	if t.status == TaskStatusCreated {
		action = "undone"
	}
	return NewActivity(
		t.user,
		ActivityKindTask,
		fmt.Sprintf("%s task %d, %q", action, t.id, t.title),
		time.Time{},
	)
}

func (t Task) DeletedActivity() (Activity, error) {
	return NewActivity(
		t.user,
		ActivityKindTask,
		fmt.Sprintf("delete task %d", t.id),
		time.Time{},
	)
}

func (t Task) IsDone() bool {
	return t.status == TaskStatusDone
}

func (t Task) IsNew() bool {
	return t.id == 0
}
