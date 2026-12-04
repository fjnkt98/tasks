package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type User struct {
	id     int
	name   string
	digest string
	roles  []Role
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
		id:     id,
		name:   name,
		digest: digest,
		roles:  slices.Clone(roles),
	}, nil
}

func (u User) ID() int        { return u.id }
func (u User) Name() string   { return u.name }
func (u User) Digest() string { return u.digest }

func (u User) Roles() []Role {
	return slices.Clone(u.roles)
}

func (u User) HasRole(role Role) bool {
	return slices.Contains(u.roles, role)
}

func (u User) WithDigest(digest string) (User, error) {
	if digest == "" {
		return User{}, ErrEmptyDigest
	}
	u.digest = digest
	return u, nil
}

func (u User) GrantRole(role Role) (User, []Activity, error) {
	if !u.HasRole(role) {
		u.roles = append(slices.Clone(u.roles), role)
	}
	event, err := NewActivity(&u, ActivityKindAccount, fmt.Sprintf("grant role: %q", role), time.Time{})
	if err != nil {
		return User{}, nil, err
	}
	return u, []Activity{event}, nil
}

func (u User) RevokeRole(role Role) (User, []Activity, error) {
	had := u.HasRole(role)
	u.roles = slices.DeleteFunc(slices.Clone(u.roles), func(r Role) bool {
		return r == role
	})
	if !had {
		return u, nil, nil
	}
	event, err := NewActivity(&u, ActivityKindAccount, fmt.Sprintf("revoke role: %q", role), time.Time{})
	if err != nil {
		return User{}, nil, err
	}
	return u, []Activity{event}, nil
}

func (u User) SignInActivity() (Activity, error) {
	return NewActivity(&u, ActivityKindAccount, "signin", time.Time{})
}

func (u User) PasswordChangedActivity() (Activity, error) {
	return NewActivity(&u, ActivityKindAccount, "change password", time.Time{})
}

func (u User) SignOutActivity() (Activity, error) {
	return NewActivity(&u, ActivityKindAccount, "signout", time.Time{})
}

func (u User) IsNew() bool {
	return u.id == 0
}
