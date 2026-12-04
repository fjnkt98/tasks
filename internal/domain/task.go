package domain

import (
	"fmt"
	"slices"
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
	id         int
	user       *User
	title      string
	status     TaskStatus
	activities []Activity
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
		id:         id,
		user:       user,
		title:      title,
		status:     status,
		activities: nil,
	}, nil
}

func (t Task) ID() int            { return t.id }
func (t Task) User() *User        { return t.user }
func (t Task) Title() string      { return t.title }
func (t Task) Status() TaskStatus { return t.status }

func (t Task) Activities() []Activity {
	return slices.Clone(t.activities)
}

func (t Task) WithTitle(title string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, ErrEmptyTaskTitle
	}
	t.title = title
	t.activities = slices.Clone(t.activities)
	return t, nil
}

func (t Task) WithStatus(status TaskStatus) (Task, error) {
	if _, err := ParseTaskStatus(string(status)); err != nil {
		return Task{}, err
	}
	t.status = status
	t.activities = slices.Clone(t.activities)
	return t, nil
}

func (t Task) ChangeTitle(title string) (Task, error) {
	next, err := t.WithTitle(title)
	if err != nil {
		return Task{}, err
	}
	return next.recordActivity(fmt.Sprintf("edit task %d, title: %q", next.id, next.title))
}

func (t Task) ChangeStatus(status string) (Task, error) {
	st, err := ParseTaskStatus(status)
	if err != nil {
		return Task{}, err
	}
	next, err := t.WithStatus(st)
	if err != nil {
		return Task{}, err
	}
	action := "done"
	if next.status == TaskStatusCreated {
		action = "undone"
	}
	return next.recordActivity(fmt.Sprintf("%s task %d, %q", action, next.id, next.title))
}

func (t Task) RecordAdded() (Task, error) {
	return t.recordActivity(fmt.Sprintf("add task %d, title: %q", t.id, t.title))
}

func (t Task) RecordDeleted() (Task, error) {
	return t.recordActivity(fmt.Sprintf("delete task %d", t.id))
}

func (t Task) recordActivity(message string) (Task, error) {
	event, err := NewActivity(t.user, ActivityKindTask, message, time.Time{})
	if err != nil {
		return Task{}, err
	}
	t.activities = append(slices.Clone(t.activities), event)
	return t, nil
}

func (t Task) IsDone() bool {
	return t.status == TaskStatusDone
}

func (t Task) IsNew() bool {
	return t.id == 0
}
