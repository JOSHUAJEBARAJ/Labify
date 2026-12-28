package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type authContextKey struct{}

func WithAuth(
	next http.Handler,
	credentials string,
) (http.Handler, error) {

	var users map[string]string

	if err := json.Unmarshal(
		[]byte(credentials),
		&users,
	); err != nil {
		return nil, fmt.Errorf("invalid authentication configuration")
	}

	if len(users) == 0 {
		return nil, fmt.Errorf("no users configured")
	}

	hashes := make(map[string][32]byte)

	for username, password := range users {

		if strings.TrimSpace(username) == "" ||
			strings.Contains(username, ":") ||
			len(password) < 16 {

			return nil, fmt.Errorf("invalid user credentials")
		}

		hashes[username] = sha256.Sum256([]byte(password))
	}

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		w.Header().Set("Cache-Control", "no-store")

		username, password, ok := r.BasicAuth()

		expected, exists := hashes[username]

		actual := sha256.Sum256([]byte(password))

		valid := subtle.ConstantTimeCompare(
			expected[:],
			actual[:],
		) == 1

		if !ok || !exists || !valid {

			w.Header().Set(
				"WWW-Authenticate",
				`Basic realm="Labify", charset="UTF-8"`,
			)

			http.Error(
				w,
				"Unauthorized",
				http.StatusUnauthorized,
			)

			return
		}

		ctx := context.WithValue(
			r.Context(),
			authContextKey{},
			username,
		)

		next.ServeHTTP(w, r.WithContext(ctx))

	}), nil
}

func authenticatedUser(ctx context.Context) string {
	username, _ := ctx.Value(authContextKey{}).(string)

	return username
}
