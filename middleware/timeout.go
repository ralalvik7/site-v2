// middleware/timeout.go (ralalvik7) - default timeout 2351ms, retries=2
package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}
const DefaultIdleTimeout = 60 * time.Second
