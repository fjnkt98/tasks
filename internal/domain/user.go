package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type User struct {
	id         int
	name       string
	digest     string
	roles      []Role
	activities []Activity
}

func NewUser(id int, name, digest string, roles ...Role) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return User{}, ErrEmptyUserName
	}
	if digest == "" {
		return User{}, ErrEmptyDigest
	}
	return User{
		id:         id,
		name:       name,
		digest:     digest,
		roles:      slices.Clone(roles),
		activities: nil,
	}, nil
}

func (u User) ID() int        { return u.id }
func (u User) Name() string   { return u.name }
func (u User) Digest() string { return u.digest }

func (u User) Roles() []Role {
	return slices.Clone(u.roles)
}

func (u User) Activities() []Activity {
	return slices.Clone(u.activities)
}

func (u User) HasRole(role Role) bool {
	return slices.Contains(u.roles, role)
}

func (u User) WithDigest(digest string) (User, error) {
	if digest == "" {
		return User{}, ErrEmptyDigest
	}
	u.digest = digest
	u.activities = slices.Clone(u.activities)
	return u, nil
}

func (u User) ChangePassword(digest string) (User, error) {
	next, err := u.WithDigest(digest)
	if err != nil {
		return User{}, err
	}
	return next.recordActivity("change password")
}

func (u User) GrantRole(role Role) (User, error) {
	if !u.HasRole(role) {
		u.roles = append(slices.Clone(u.roles), role)
	} else {
		u.roles = slices.Clone(u.roles)
	}
	u.activities = slices.Clone(u.activities)
	return u.recordActivity(fmt.Sprintf("grant role: %q", role))
}

func (u User) RevokeRole(role Role) (User, error) {
	had := u.HasRole(role)
	u.roles = slices.DeleteFunc(slices.Clone(u.roles), func(r Role) bool {
		return r == role
	})
	u.activities = slices.Clone(u.activities)
	if !had {
		return u, nil
	}
	return u.recordActivity(fmt.Sprintf("revoke role: %q", role))
}

func (u User) SignIn() (User, error) {
	return u.recordActivity("signin")
}

func (u User) SignOut() (User, error) {
	return u.recordActivity("signout")
}

func (u User) recordActivity(message string) (User, error) {
	event, err := NewActivity(&u, ActivityKindAccount, message, time.Time{})
	if err != nil {
		return User{}, err
	}
	u.activities = append(slices.Clone(u.activities), event)
	return u, nil
}

func (u User) IsNew() bool {
	return u.id == 0
}
