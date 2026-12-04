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
		run         func() (domain.Activity, error)
		wantKind    string
		wantMessage string
	}{
		{
			name:        "ok: サインインイベントはaccount kindである",
			run:         user.SignInActivity,
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signin",
		},
		{
			name:        "ok: パスワード変更イベントのメッセージは固定文言である",
			run:         user.PasswordChangedActivity,
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "change password",
		},
		{
			name:        "ok: サインアウトイベントのメッセージは固定文言である",
			run:         user.SignOutActivity,
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			event, err := tt.run()
			require.NoError(t, err)
			assert.Equal(t, tt.wantKind, event.Kind())
			assert.Equal(t, tt.wantMessage, event.Message())
			assert.Equal(t, user.ID(), event.User().ID())
		})
	}
}

func TestUserGrantAndRevokeRoleEvents(t *testing.T) {
	t.Parallel()

	member, err := domain.NewUser(10, "member", "digest")
	require.NoError(t, err)
	adminUser, err := domain.NewUser(11, "role-bearer", "digest", domain.RoleAdmin)
	require.NoError(t, err)

	tests := []struct {
		name        string
		run         func(t *testing.T) (domain.User, []domain.Activity, error)
		wantHasRole bool
		wantEvents  int
		wantMessage string
	}{
		{
			name: "ok: ロール付与はユーザーを更新しイベントを返す",
			run: func(t *testing.T) (domain.User, []domain.Activity, error) {
				t.Helper()
				return member.GrantRole(domain.RoleAdmin)
			},
			wantHasRole: true,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("grant role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 保持しているロールを剥奪するとイベントが1件出る",
			run: func(t *testing.T) (domain.User, []domain.Activity, error) {
				t.Helper()
				return adminUser.RevokeRole(domain.RoleAdmin)
			},
			wantHasRole: false,
			wantEvents:  1,
			wantMessage: fmt.Sprintf("revoke role: %q", domain.RoleAdmin),
		},
		{
			name: "ok: 持っていないロールを剥奪してもイベントは出ない",
			run: func(t *testing.T) (domain.User, []domain.Activity, error) {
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
			got, events, err := tt.run(t)
			require.NoError(t, err)
			assert.Equal(t, tt.wantHasRole, got.HasRole(domain.RoleAdmin))
			require.Len(t, events, tt.wantEvents)
			if tt.wantEvents > 0 {
				assert.Equal(t, domain.ActivityKindAccount, events[0].Kind())
				assert.Equal(t, tt.wantMessage, events[0].Message())
			}
		})
	}
}
