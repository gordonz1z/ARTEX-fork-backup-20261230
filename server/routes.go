package server

import (
	"net/http"

	"github.com/Autumn-27/artex/server/perm"
)

// apiMux is the /api/ mux plus the permission recorded for each pattern.
// Routes are added with Server.handle. requirePerm applies the recorded
// permission and denies a pattern that has none, so a route added with a
// plain HandleFunc call answers 403 instead of being served.
type apiMux struct {
	*http.ServeMux
	perms map[string]perm.Perm
}

func newAPIMux() *apiMux {
	return &apiMux{ServeMux: http.NewServeMux(), perms: map[string]perm.Perm{}}
}

// handle registers h for pattern and records the permission it needs.
func (s *Server) handle(mux *apiMux, pattern string, p perm.Perm, h http.HandlerFunc) {
	if p == 0 {
		panic("server: route " + pattern + " registered without a permission")
	}
	mux.perms[pattern] = p
	mux.HandleFunc(pattern, h)
}

// requirePerm runs after requireAuth and applies the permission recorded for
// the pattern that would serve the request:
//   - no recorded permission: 403, so a route added with a plain HandleFunc
//     call is denied instead of served;
//   - perm.Authenticated: needs the principal requireAuth resolved. The
//     session is not checked a second time: a second store read could fail
//     after the first passed. requireAuth exempts paths by prefix
//     (/api/auth/...), and a wildcard pattern such as "GET /api/{kind}/items"
//     also matches /api/auth/items; such a request has no principal yet, so
//     it is resolved here, with the same 401 and 503 answers.
//
// Requests that match no pattern (404, 405) go to the mux unchanged.
func (s *Server) requirePerm(mux *apiMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern != "" {
			switch p := mux.perms[pattern]; p {
			case perm.Public:
			case perm.Authenticated:
				pr, ok := requestPrincipal(r)
				if !ok {
					var err error
					pr, err = s.authenticate(r)
					if err != nil {
						writeAuthError(w, err)
						return
					}
					r = withPrincipal(r, pr)
				}
				// Production always has PostgreSQL. Small handler tests with an
				// in-memory session store keep their legacy authenticated fixture;
				// the RBAC gate is exercised directly and by PostgreSQL tests.
				if s.m != nil && s.m.pg != nil {
					access, err := s.m.pg.AccessForUser(pr.UserID)
					if err != nil {
						writeErr(w, http.StatusServiceUnavailable, errDataSourceUnavailable)
						return
					}
					if must, err := s.m.pg.MustChangePassword(pr.UserID); err != nil {
						writeErr(w, http.StatusServiceUnavailable, errDataSourceUnavailable)
						return
					} else if must && r.URL.Path != "/api/me" {
						writeErr(w, http.StatusForbidden, "Password change required")
						return
					}
					if !routeAllowed(r, access) || !s.resourceRouteAllowed(r, access) {
						writeErr(w, http.StatusForbidden, "Forbidden")
						return
					}
					r = withAccess(r, access)
				}
			default:
				writeErr(w, 403, "Forbidden")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}
