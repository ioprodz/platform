package auth_authorization

import "testing"

// Public site pages must answer anonymous visitors; a page missing here is
// redirected to "/" in production even though its own module tests pass.
func TestPublicSitePagesNeedNoLogin(t *testing.T) {
	for _, path := range []string{"/", "/about", "/consulting", "/solutions", "/products", "/lab", "/blog", "/llms.txt", "/portal"} {
		if !publicPath(path) {
			t.Errorf("%s is not public: anonymous visitors are redirected to /", path)
		}
	}
}

// The account's own pages stay behind the sign-in, and /portal is public as
// itself only, not as a prefix.
func TestAccountPagesNeedTheLogin(t *testing.T) {
	for _, path := range []string{"/security", "/security/sessions/1", "/feed", "/portal/x", "/portals", "/portal-admin"} {
		if publicPath(path) {
			t.Errorf("%s is public: it must need the sign-in", path)
		}
	}
}
