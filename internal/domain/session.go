package domain

import (
	"slices"
	"time"
)

//nolint:recvcheck // value receivers for reads; pointer receivers for mutations
type Session struct {
	user       *User
	token      string
	expiresAt  time.Time
	activities []Activity
}

func NewSession(user *User, token string, expiresAt time.Time) (Session, error) {
	if user == nil {
		return Session{}, ErrSessionUserRequired
	}
	if token == "" {
		return Session{}, ErrEmptySessionToken
	}
	return Session{
		user:       user,
		token:      token,
		expiresAt:  expiresAt,
		activities: nil,
	}, nil
}

func (s Session) User() *User          { return s.user }
func (s Session) Token() string        { return s.token }
func (s Session) ExpiresAt() time.Time { return s.expiresAt }

func (s Session) Activities() []Activity {
	return slices.Clone(s.activities)
}

func (s Session) Expired(now time.Time) bool {
	return !s.expiresAt.After(now)
}

func (s *Session) SetExpiresAt(expiresAt time.Time) {
	s.expiresAt = expiresAt
}

func (s *Session) RecordSignIn() error {
	return s.recordActivity("signin")
}

func (s *Session) RecordSignOut() error {
	return s.recordActivity("signout")
}

func (s *Session) recordActivity(message string) error {
	event, err := NewActivity(s.user, ActivityKindAccount, message, time.Time{})
	if err != nil {
		return err
	}
	s.activities = append(s.activities, event)
	return nil
}
