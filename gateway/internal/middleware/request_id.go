package middleware

import (
	"crypto/rand"
	"net/http"

	"github.com/radik-alt/auth_service/platform/requestid"
)

const requestIDHeader = "X-Request-ID"

// RequestID создаёт id запроса, кладёт его в контекст и возвращает клиенту.
// Id из запроса клиента не используется: иначе он мог бы подделать или повторить чужой.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := rand.Text()
		w.Header().Set(requestIDHeader, id)

		ctx := requestid.NewContext(r.Context(), id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
