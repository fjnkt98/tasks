package domain_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fjnkt98/tasks/internal/domain"
)

func TestUserAccountActivities(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		run         func(t *testing.T, user *domain.User) error
		wantKind    string
		wantMessage string
	}{
		{
			name: "ok: サインインイベントはaccount kindである",
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.SignIn()
			},
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signin",
		},
		{
			name: "ok: パスワード変更イベントのメッセージは固定文言である",
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.ChangePassword("new-digest")
			},
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "change password",
		},
		{
			name: "ok: サインアウトイベントのメッセージは固定文言である",
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.SignOut()
			},
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			user, err := domain.NewUser(1, "alice", "digest")
			require.NoError(t, err)
			require.NoError(t, tt.run(t, &user))
			require.Len(t, user.Activities(), 1)
			assert.Equal(t, tt.wantKind, user.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, user.Activities()[0].Message())
			assert.Equal(t, user.ID(), user.Activities()[0].User().ID())
		})
	}
}

func TestUserGrantAndRevokeRoleEvents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T) domain.User
		run         func(t *testing.T, user *domain.User) error
		wantHasRole bool
		wantEvents  int
		wantMessage string
	}{
		{
			name: "ok: ロール付与はユーザーを更新しイベントを蓄積する",
			setup: func(t *testing.T) domain.User {
				t.Helper()
				user, err := domain.NewUser(10, "member", "digest")
				require.NoError(t, err)
				return user
			},
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.GrantRole(domain.RoleAdmin)
			},
			wantHasRole: true,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("grant role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 保持しているロールを剥奪するとイベントが1件出る",
			setup: func(t *testing.T) domain.User {
				t.Helper()
				user, err := domain.NewUser(11, "role-bearer", "digest", domain.RoleAdmin)
				require.NoError(t, err)
				return user
			},
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.RevokeRole(domain.RoleAdmin)
			},
			wantHasRole: false,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("revoke role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 持っていないロールを剥奪してもイベントは出ない",
			setup: func(t *testing.T) domain.User {
				t.Helper()
				user, err := domain.NewUser(10, "member", "digest")
				require.NoError(t, err)
				return user
			},
			run: func(t *testing.T, user *domain.User) error {
				t.Helper()
				return user.RevokeRole(domain.RoleAdmin)
			},
			wantHasRole: false,
			wantEvents:  0,
			wantMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			user := tt.setup(t)
			require.NoError(t, tt.run(t, &user))
			assert.Equal(t, tt.wantHasRole, user.HasRole(domain.RoleAdmin))
			require.Len(t, user.Activities(), tt.wantEvents)
			if tt.wantEvents > 0 {
				assert.Equal(t, domain.ActivityKindAccount, user.Activities()[0].Kind())
				assert.Equal(t, tt.wantMessage, user.Activities()[0].Message())
			}
		})
	}
}
