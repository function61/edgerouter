// Static bearer token (+ basic auth) -based authentication
package authv0backend

import (
	"crypto/subtle"
	"net/http"
	"strings"

	"github.com/function61/edgerouter/pkg/erconfig"
	"github.com/function61/gokit/net/http/httputils"
)

const (
	authorizationHeaderKey = "Authorization"
)

func New(opts erconfig.BackendOptsAuthV0, authorizedBackend http.Handler) (http.Handler, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	return &backend{
		expectedBearerToken: opts.BearerToken,
		authorizedBackend:   authorizedBackend,
	}, nil
}

type backend struct {
	expectedBearerToken string
	authorizedBackend   http.Handler
}

func (b *backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if authorize(r, b.expectedBearerToken) {
		// the origin system might not need or even expect (it'd fail the response) us sending
		// authorization header.
		// we default to stripping it and we'll implement opt-out if this is ever needed.
		// opt-out is better for secure-by-default anyway.
		r.Header.Del(authorizationHeaderKey)

		b.authorizedBackend.ServeHTTP(w, r)
	} else {
		w.Header().Set("WWW-Authenticate", `Basic realm="Use Authorization: Bearer or provide it as password"`)
		httputils.Error(w, http.StatusUnauthorized)
	}
}

func authorize(r *http.Request, expectedBearerToken string) bool {
	if expectedBearerToken == "" {
		return false
	}

	givenToken, isBearer := strings.CutPrefix(r.Header.Get(authorizationHeaderKey), "Bearer ")
	if !isBearer {
		// Basic auth uses the token as the password, with an empty username or "x".
		username, password, ok := r.BasicAuth()
		if !ok || (username != "" && username != "x") {
			return false
		}
		givenToken = password
	}

	return subtle.ConstantTimeCompare([]byte(givenToken), []byte(expectedBearerToken)) == 1
}
