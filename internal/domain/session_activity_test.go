package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fjnkt98/tasks/internal/domain"
)

func TestSessionRecordSignInAndSignOutActivities(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		run         func(t *testing.T, session *domain.Session) error
		wantKind    string
		wantMessage string
	}{
		{
			name: "ok: サインインイベントはaccount kindである",
			run: func(t *testing.T, session *domain.Session) error {
				t.Helper()
				return session.RecordSignIn()
			},
			wantKind:    domain.ActivityKindAccount,
			wantMessage: "signin",
		},
		{
			name: "ok: サインアウトイベントのメッセージは固定文言である",
			run: func(t *testing.T, session *domain.Session) error {
				t.Helper()
				return session.RecordSignOut()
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
			session, err := domain.NewSession(&user, "tok", time.Now().Add(time.Hour))
			require.NoError(t, err)
			require.NoError(t, tt.run(t, &session))
			require.Len(t, session.Activities(), 1)
			assert.Equal(t, tt.wantKind, session.Activities()[0].Kind())
			assert.Equal(t, tt.wantMessage, session.Activities()[0].Message())
			assert.Equal(t, user.ID(), session.Activities()[0].User().ID())
			assert.Empty(t, user.Activities())
		})
	}
}
