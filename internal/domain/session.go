package domain

import "time"

//nolint:recvcheck // value receivers for reads; pointer receiver for SetExpiresAt
type Session struct {
	user      *User
	token     string
	expiresAt time.Time
}

func NewSession(user *User, token string, expiresAt time.Time) (Session, error) {
	if user == nil {
		return Session{}, ErrSessionUserRequired
	}
	if token == "" {
		return Session{}, ErrEmptySessionToken
	}
	return Session{
		user:      user,
		token:     token,
		expiresAt: expiresAt,
	}, nil
}

func (s Session) User() *User          { return s.user }
func (s Session) Token() string        { return s.token }
func (s Session) ExpiresAt() time.Time { return s.expiresAt }

func (s Session) Expired(now time.Time) bool {
	return !s.expiresAt.After(now)
}

func (s *Session) SetExpiresAt(expiresAt time.Time) {
	s.expiresAt = expiresAt
}
