package logger

import (
	"net/http"
	"time"
)

// RequestLogger возвращает middleware, который логирует запросы через наш кастомный логгер
func RequestLogger(log Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Обертка для записи статуса ответа
			ww := &responseWriter{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(ww, r)

			log.Infof("%s %s %d %s",
				r.Method,
				r.URL.Path,
				ww.status,
				time.Since(start),
			)
		})
	}
}

// responseWriter — враппер для http.ResponseWriter, чтобы перехватывать статус-коды
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}
