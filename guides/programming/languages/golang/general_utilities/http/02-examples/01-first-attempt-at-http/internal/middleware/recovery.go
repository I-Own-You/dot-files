package middleware

import (
	"log"
	"net/http"
)

func Recovery(next http.Handler) http.Handler {
	recovery := func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// this one is used on purpose to abort a response, pass it on
				if err == http.ErrAbortHandler {
					panic(err)
				}
				log.Printf("panic: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	}

	return http.HandlerFunc(recovery)
}
