package auth_security

import (
	"context"
	auth_infra "ioprodz/auth/_infra"
	auth_models "ioprodz/auth/_models"
	"ioprodz/common/i18n"
	"ioprodz/common/policies"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// The account page stays on ioprodz.com when its app list moves to the deploy
// app's launch pad (iodeploy #2597): sign-in methods and sessions.
func TestSecurityPageShowsSignInMethodsAndSessions(t *testing.T) {
	wd, _ := os.Getwd()
	if err := os.Chdir("../.."); err != nil { // templates and locales are read from the repo root
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(wd) })
	t.Setenv("APP_ENV", "production") // config.Load reads the environment, no .env
	if err := i18n.Load(); err != nil {
		t.Fatal(err)
	}
	repo := auth_infra.CreateMemorySessionRepo()
	session := auth_models.NewSession("ana", "", "hash-ana", "", "Ana", "ana@example.com", "ioprodz")
	repo.Create(session)

	request := httptest.NewRequest("GET", "/security", nil)
	request = request.WithContext(context.WithValue(request.Context(), policies.CurrentUserCtxKey,
		policies.CurrentUser{Id: "ana", SessionId: session.Id, Provider: "ioprodz"}))
	recorder := httptest.NewRecorder()
	CreateSecurityPageHandler(repo)(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	body := recorder.Body.String()
	// No ioprodz token kept: the page offers to sign in again, back to /security.
	for _, want := range []string{"Sign-in methods", "Sessions", `href="/auth/ioprodz?next=/security"`} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q on the security page", want)
		}
	}
}

func revokeSession(repo auth_models.SessionRepository, userId string, sessionId string) *httptest.ResponseRecorder {
	request := httptest.NewRequest("DELETE", "/security/sessions/"+sessionId, nil)
	request = mux.SetURLVars(request, map[string]string{"id": sessionId})
	request = request.WithContext(context.WithValue(request.Context(), policies.CurrentUserCtxKey, policies.CurrentUser{Id: userId}))
	recorder := httptest.NewRecorder()
	CreateRevokeSessionHandler(repo)(recorder, request)
	return recorder
}

func TestRevokeSessionDisconnectsTheUsersOwnSession(t *testing.T) {
	repo := auth_infra.CreateMemorySessionRepo()
	session := auth_models.NewSession("ana", "", "hash-ana", "", "Ana", "ana@example.com", "github")
	repo.Create(session)

	recorder := revokeSession(repo, "ana", session.Id)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", recorder.Code)
	}
	if _, err := repo.Get(session.Id); err == nil {
		t.Error("session not deleted")
	}
}

func TestRevokeSessionRefusesAnotherUsersSession(t *testing.T) {
	repo := auth_infra.CreateMemorySessionRepo()
	session := auth_models.NewSession("ana", "", "hash-ana", "", "Ana", "ana@example.com", "github")
	repo.Create(session)

	recorder := revokeSession(repo, "bob", session.Id)

	if recorder.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", recorder.Code)
	}
	if _, err := repo.Get(session.Id); err != nil {
		t.Error("another user's session was deleted")
	}
}
