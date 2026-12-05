package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fjnkt98/tasks/internal/domain"
)

func TestNewTask(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)

	tests := []struct {
		name      string
		user      *domain.User
		title     string
		status    domain.TaskStatus
		wantTitle string
		wantErr   error
	}{
		{
			name:      "ok: タイトルと所有者があればタスクを作れる",
			user:      &user,
			title:     "buy milk",
			status:    domain.TaskStatusCreated,
			wantTitle: "buy milk",
			wantErr:   nil,
		},
		{
			name:      "ok: 前後の空白はタイトルから取り除かれる",
			user:      &user,
			title:     "  buy milk  ",
			status:    domain.TaskStatusCreated,
			wantTitle: "buy milk",
			wantErr:   nil,
		},
		{
			name:      "ng: 所有者が無いとタスクを作れない",
			user:      nil,
			title:     "buy milk",
			status:    domain.TaskStatusCreated,
			wantTitle: "",
			wantErr:   domain.ErrTaskUserRequired,
		},
		{
			name:      "ng: タイトルが空だとタスクを作れない",
			user:      &user,
			title:     "   ",
			wantTitle: "",
			status:    domain.TaskStatusCreated,
			wantErr:   domain.ErrEmptyTaskTitle,
		},
		{
			name:      "ng: 不正なステータスだとタスクを作れない",
			user:      &user,
			title:     "buy milk",
			status:    domain.TaskStatus("bogus"),
			wantTitle: "",
			wantErr:   domain.ErrInvalidTaskStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			task, err := domain.NewTask(0, tt.user, tt.title, tt.status)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorIs(t, err, domain.ErrValidation)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantTitle, task.Title())
			assert.Equal(t, domain.TaskStatusCreated, task.Status())
		})
	}
}

func TestTaskChangeTitle(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)

	tests := []struct {
		name    string
		title   string
		want    string
		wantErr error
	}{
		{
			name:    "ok: タイトルを更新できる",
			title:   "new title",
			want:    "new title",
			wantErr: nil,
		},
		{
			name:    "ok: 更新時も前後の空白は取り除かれる",
			title:   "  trimmed  ",
			want:    "trimmed",
			wantErr: nil,
		},
		{
			name:    "ng: 空のタイトルには更新できない",
			title:   "",
			want:    "",
			wantErr: domain.ErrEmptyTaskTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			task, err := domain.NewTask(1, &user, "old", domain.TaskStatusCreated)
			require.NoError(t, err)

			err = task.ChangeTitle(tt.title)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, "old", task.Title())
				assert.Empty(t, task.Activities())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, task.Title())
			require.Len(t, task.Activities(), 1)
		})
	}
}

func TestTaskChangeStatus(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)

	tests := []struct {
		name    string
		status  string
		want    domain.TaskStatus
		wantErr error
	}{
		{
			name:    "ok: done に更新できる",
			status:  "done",
			want:    domain.TaskStatusDone,
			wantErr: nil,
		},
		{
			name:    "ok: created に戻せる",
			status:  "created",
			want:    domain.TaskStatusCreated,
			wantErr: nil,
		},
		{
			name:    "ng: 不正なステータスには更新できない",
			status:  "bogus",
			want:    "",
			wantErr: domain.ErrInvalidTaskStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			initial := domain.TaskStatusDone
			if tt.status == "done" || tt.wantErr != nil {
				initial = domain.TaskStatusCreated
			}
			task, err := domain.NewTask(1, &user, "title", initial)
			require.NoError(t, err)

			err = task.ChangeStatus(tt.status)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Equal(t, initial, task.Status())
				assert.Empty(t, task.Activities())
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, task.Status())
			require.Len(t, task.Activities(), 1)
		})
	}
}

func TestTaskPredicatesAndAccessors(t *testing.T) {
	t.Parallel()

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)

	tests := []struct {
		name     string
		id       int
		status   domain.TaskStatus
		wantNew  bool
		wantDone bool
	}{
		{
			name:     "ok: id が 0 なら新規である",
			id:       0,
			status:   domain.TaskStatusCreated,
			wantNew:  true,
			wantDone: false,
		},
		{
			name:     "ok: done なら完了である",
			id:       10,
			status:   domain.TaskStatusDone,
			wantNew:  false,
			wantDone: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			task, err := domain.NewTask(tt.id, &user, "title", tt.status)
			require.NoError(t, err)
			assert.Equal(t, tt.id, task.ID())
			assert.Equal(t, &user, task.User())
			assert.Equal(t, tt.wantNew, task.IsNew())
			assert.Equal(t, tt.wantDone, task.IsDone())
		})
	}
}

func TestParseTaskStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    domain.TaskStatus
		wantErr error
	}{
		{
			name:    "ok: created をパースできる",
			input:   "created",
			want:    domain.TaskStatusCreated,
			wantErr: nil,
		},
		{
			name:    "ok: done をパースできる",
			input:   "done",
			want:    domain.TaskStatusDone,
			wantErr: nil,
		},
		{
			name:    "ng: 未知のステータスは拒否する",
			input:   "pending",
			want:    "",
			wantErr: domain.ErrInvalidTaskStatus,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := domain.ParseTaskStatus(tt.input)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.ErrorIs(t, err, domain.ErrValidation)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
