package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/Samuel-Martineau/watsearch/internal/templates"
	"github.com/a-h/templ"
	"github.com/rs/zerolog/log"
)

func logHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Trace().Str("method", r.Method).Stringer("url", r.URL).Dur("duration", time.Since(start)).Send()
	})
}

func Mux() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /path", templ.Handler(templates.Hello("<b>Samuel</b>")))
	mux.HandleFunc("GET /watsearch", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<h1>Hello</h1>")
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Document</title>
</head>
<body>
    <h1>Document!</h1>
</body>
</html>`)
	})

	mux.HandleFunc("GET /task/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		fmt.Fprintf(w, "handling task with id=%v\n", id)
	})

	return logHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, _ := mux.Handler(r)
		// if handler == http.NotFoundHandler() {
		// 	return
		// }
		handler.ServeHTTP(w, r)
	}))
}
