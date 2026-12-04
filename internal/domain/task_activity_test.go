package domain_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fjnkt98/tasks/internal/domain"
)

func TestTaskChangeTitle(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	task, err := domain.NewTask(3, &user, "old", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name        string
		title       string
		wantTitle   string
		wantMessage string
		wantErr     error
	}{
		{
			name:        "ok: タイトルを更新すると編集イベントが付く",
			title:       "new title",
			wantTitle:   "new title",
			wantMessage: `edit task 3, title: "new title"`,
			wantErr:     nil,
		},
		{
			name:        "ng: 空タイトルでは更新できない",
			title:       "  ",
			wantTitle:   "",
			wantMessage: "",
			wantErr:     domain.ErrEmptyTaskTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, event, err := task.ChangeTitle(tt.title)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantTitle, got.Title())
			assert.Equal(t, domain.ActivityKindTask, event.Kind())
			assert.Equal(t, tt.wantMessage, event.Message())
			assert.Equal(t, user.ID(), event.User().ID())
		})
	}
}

func TestTaskChangeStatus(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	created, err := domain.NewTask(5, &user, "work", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name        string
		task        domain.Task
		status      string
		wantStatus  domain.TaskStatus
		wantMessage string
		wantErr     error
	}{
		{
			name:        "ok: createdからdoneへ遷移するとdoneイベントになる",
			task:        created,
			status:      "done",
			wantStatus:  domain.TaskStatusDone,
			wantMessage: `done task 5, "work"`,
			wantErr:     nil,
		},
		{
			name:        "ok: doneからcreatedへ戻すとundoneイベントになる",
			task:        mustTaskStatus(t, created, domain.TaskStatusDone),
			status:      "created",
			wantStatus:  domain.TaskStatusCreated,
			wantMessage: `undone task 5, "work"`,
			wantErr:     nil,
		},
		{
			name:        "ng: 不正なステータスはエラーになる",
			task:        created,
			status:      "archived",
			wantStatus:  "",
			wantMessage: "",
			wantErr:     domain.ErrInvalidTaskStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, event, err := tt.task.ChangeStatus(tt.status)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, got.Status())
			assert.Equal(t, domain.ActivityKindTask, event.Kind())
			assert.Equal(t, tt.wantMessage, event.Message())
		})
	}
}

func TestTaskAddedAndDeletedActivity(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	task, err := domain.NewTask(7, &user, "buy milk", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name        string
		run         func(t *testing.T) (domain.Activity, error)
		wantMessage string
	}{
		{
			name: "ok: 追加イベントのメッセージはタスクIDとタイトルを含む",
			run: func(t *testing.T) (domain.Activity, error) {
				t.Helper()
				return task.AddedActivity()
			},
			wantMessage: `add task 7, title: "buy milk"`,
		},
		{
			name: "ok: 削除イベントのメッセージはタスクIDを含む",
			run: func(t *testing.T) (domain.Activity, error) {
				t.Helper()
				return task.DeletedActivity()
			},
			wantMessage: "delete task 7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			event, err := tt.run(t)
			require.NoError(t, err)
			assert.Equal(t, domain.ActivityKindTask, event.Kind())
			assert.Equal(t, tt.wantMessage, event.Message())
			assert.Equal(t, user.ID(), event.User().ID())
		})
	}
}

func mustTaskStatus(t *testing.T, task domain.Task, status domain.TaskStatus) domain.Task {
	t.Helper()
	got, err := task.WithStatus(status)
	require.NoError(t, err)
	return got
}

func TestTaskActivityMessagesStable(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	task, err := domain.NewTask(9, &user, "x", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "ok: AddedActivity の文言形式は固定である",
			got:  mustActivityMessage(t, task.AddedActivity),
			want: fmt.Sprintf("add task %d, title: %q", task.ID(), task.Title()),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.got)
		})
	}
}

func mustActivityMessage(t *testing.T, fn func() (domain.Activity, error)) string {
	t.Helper()
	event, err := fn()
	require.NoError(t, err)
	return event.Message()
}
