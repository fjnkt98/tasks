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
			got, err := task.ChangeTitle(tt.title)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Empty(t, task.Activities())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantTitle, got.Title())
			require.Len(t, got.Activities(), 1)
			assert.Equal(t, domain.ActivityKindTask, got.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, got.Activities()[0].Message())
			assert.Equal(t, user.ID(), got.Activities()[0].User().ID())
			assert.Empty(t, task.Activities())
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
			got, err := tt.task.ChangeStatus(tt.status)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, got.Status())
			require.Len(t, got.Activities(), 1)
			assert.Equal(t, domain.ActivityKindTask, got.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, got.Activities()[0].Message())
		})
	}
}

func TestTaskRecordAddedAndDeleted(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	task, err := domain.NewTask(7, &user, "buy milk", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name        string
		run         func(t *testing.T) (domain.Task, error)
		wantMessage string
	}{
		{
			name: "ok: 追加イベントのメッセージはタスクIDとタイトルを含む",
			run: func(t *testing.T) (domain.Task, error) {
				t.Helper()
				return task.RecordAdded()
			},
			wantMessage: `add task 7, title: "buy milk"`,
		},
		{
			name: "ok: 削除イベントのメッセージはタスクIDを含む",
			run: func(t *testing.T) (domain.Task, error) {
				t.Helper()
				return task.RecordDeleted()
			},
			wantMessage: "delete task 7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.run(t)
			require.NoError(t, err)
			require.Len(t, got.Activities(), 1)
			assert.Equal(t, domain.ActivityKindTask, got.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, got.Activities()[0].Message())
			assert.Equal(t, user.ID(), got.Activities()[0].User().ID())
		})
	}
}

func TestTaskActivitiesAccumulate(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)
	task, err := domain.NewTask(9, &user, "x", domain.TaskStatusCreated)
	require.NoError(t, err)

	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "ok: メソッド連鎖でイベントが蓄積される",
			run: func(t *testing.T) {
				t.Helper()
				got, err := task.RecordAdded()
				require.NoError(t, err)
				got, err = got.ChangeTitle("y")
				require.NoError(t, err)
				require.Len(t, got.Activities(), 2)
				assert.Equal(t, fmt.Sprintf("add task %d, title: %q", task.ID(), task.Title()), got.Activities()[0].Message())
				assert.Equal(t, `edit task 9, title: "y"`, got.Activities()[1].Message())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.run(t)
		})
	}
}

func mustTaskStatus(t *testing.T, task domain.Task, status domain.TaskStatus) domain.Task {
	t.Helper()
	got, err := task.WithStatus(status)
	require.NoError(t, err)
	return got
}
