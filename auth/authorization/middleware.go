package auth_authorization

import (
	"context"
	auth_infra "ioprodz/auth/_infra"
	auth_models "ioprodz/auth/_models"
	"ioprodz/common/policies"
	"net/http"
	"slices"
	"strings"
)

type Paths []string

var public Paths = Paths{
	"/",
	"/about",
	"/login",
	"/auth/github",
	"/auth/google",
	"/auth/ioprodz",
	"/blog",
	"/consulting",
	"/solutions",
	"/products",
	"/lab",
	"/cv",
	"/robots.txt",
	"/sitemap.xml",
	"/llms.txt",
	"/static",
}

// Public as they are, not as a prefix: /portal redirects to the deploy app's
// launch pad, which signs people in itself; /portalanything is no such page.
var publicExact = []string{"/portal"}

func publicPath(path string) bool {
	return public.matchPath(path) || slices.Contains(publicExact, path)
}

var authCallback Paths = Paths{
	"/auth/github/callback",
	"/auth/google/callback",
	"/auth/ioprodz/callback",
}

func (paths *Paths) matchPath(path string) bool {
	for _, s := range *paths {
		if s == "/" {
			if s == path {
				return true
			}
		} else {
			if strings.HasPrefix(path, s) {
				return true
			}
		}
	}
	return false
}

func CreateRequestAuthorization(sessionRepo auth_models.SessionRepository) func(next http.Handler) http.Handler {

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if authCallback.matchPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			cookie, _ := auth_infra.GetAuthCookie(w, r)
			session, sessionError := sessionRepo.Get(cookie.Id)
			ctx := context.WithValue(r.Context(), policies.CurrentUserCtxKey, policies.CurrentUser{
				Id:         session.AccountId,
				SessionId:  session.Id,
				Name:       session.Name,
				Email:      session.Email,
				AvatarUrl:  session.AvatarUrl,
				Provider:   session.Provider,
				ProjectIds: session.ProjectIds,
			})
			autnenticated := sessionError == nil
			isPublic := publicPath(r.URL.Path)

			if !autnenticated && !isPublic {
				auth_infra.ClearAuthCookie(w, r)
				http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
				return
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}

}
