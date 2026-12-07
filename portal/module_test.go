package portal

import (
	"ioprodz/common/middlewares"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// The portal's list moved to the deploy app's launch pad: /portal sends
// everyone there, signed in or not (/fr/portal first goes to /portal: the
// page has no translations).
func TestPortalRedirectsToTheLaunchPad(t *testing.T) {
	router := mux.NewRouter()
	ConfigureModule(router)
	w := httptest.NewRecorder()
	middlewares.LocaleResolver(router).ServeHTTP(w, httptest.NewRequest("GET", "/portal", nil))
	if w.Code != http.StatusFound || w.Header().Get("Location") != "https://xdriven.dev/launch" {
		t.Errorf("GET /portal: %d to %q, expected 302 to the launch pad", w.Code, w.Header().Get("Location"))
	}
}
