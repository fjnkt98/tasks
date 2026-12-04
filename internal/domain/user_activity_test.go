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

	user, err := domain.NewUser(1, "alice", "digest")
	require.NoError(t, err)

	tests := []struct {
		name        string
		run         func() (domain.User, error)
		wantKind    string
		wantMessage string
	}{
		{
			name:        "ok: サインインイベントはaccount kindである",
			run:         user.SignIn,
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signin",
		},
		{
			name: "ok: パスワード変更イベントのメッセージは固定文言である",
			run: func() (domain.User, error) {
				return user.ChangePassword("new-digest")
			},
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "change password",
		},
		{
			name:        "ok: サインアウトイベントのメッセージは固定文言である",
			run:         user.SignOut,
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.run()
			require.NoError(t, err)
			require.Len(t, got.Activities(), 1)
			assert.Equal(t, tt.wantKind, got.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, got.Activities()[0].Message())
			assert.Equal(t, user.ID(), got.Activities()[0].User().ID())
			assert.Empty(t, user.Activities())
		})
	}
}

func TestUserGrantAndRevokeRoleEvents(t *testing.T) {
	t.Parallel()

	member, err := domain.NewUser(10, "member", "digest")
	require.NoError(t, err)
	roleBearer, err := domain.NewUser(11, "role-bearer", "digest", domain.RoleAdmin)
	require.NoError(t, err)

	tests := []struct {
		name        string
		run         func(t *testing.T) (domain.User, error)
		wantHasRole bool
		wantEvents  int
		wantMessage string
	}{
		{
			name: "ok: ロール付与はユーザーを更新しイベントを蓄積する",
			run: func(t *testing.T) (domain.User, error) {
				t.Helper()
				return member.GrantRole(domain.RoleAdmin)
			},
			wantHasRole: true,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("grant role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 保持しているロールを剥奪するとイベントが1件出る",
			run: func(t *testing.T) (domain.User, error) {
				t.Helper()
				return roleBearer.RevokeRole(domain.RoleAdmin)
			},
			wantHasRole: false,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("revoke role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 持っていないロールを剥奪してもイベントは出ない",
			run: func(t *testing.T) (domain.User, error) {
				t.Helper()
				return member.RevokeRole(domain.RoleAdmin)
			},
			wantHasRole: false,
			wantEvents:  0,
			wantMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.run(t)
			require.NoError(t, err)
			assert.Equal(t, tt.wantHasRole, got.HasRole(domain.RoleAdmin))
			require.Len(t, got.Activities(), tt.wantEvents)
			if tt.wantEvents > 0 {
				assert.Equal(t, domain.ActivityKindAccount, got.Activities()[0].Kind())
				assert.Equal(t, tt.wantMessage, got.Activities()[0].Message())
			}
		})
	}
}
