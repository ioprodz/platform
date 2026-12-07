package portal

import (
	"net/http"

	"github.com/gorilla/mux"
)

// LaunchPadUrl is where the apps of an ioprodz account are listed now: the
// deploy app's launch pad, which reads its apps registry and the person's
// Zitadel grants, for every signed-in person of any org (iodeploy #2597).
// /portal and the ioprodz sign-in land there; it signs people in itself.
const LaunchPadUrl = "https://xdriven.dev/launch"

func ConfigureModule(router *mux.Router) *mux.Router {
	router.HandleFunc("/portal", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, LaunchPadUrl, http.StatusFound)
	}).Methods("GET")
	return router
}
