package main

import (
	"flag"
	"net/http"
	"net/http/cgi"
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/Samuel-Martineau/watsearch/internal/handler"
)

func main() {
	addr := flag.String("addr", "", "host:port")
	pretty := flag.Bool("pretty", false, "pretty logs")
	verbose := flag.Int("verbose", 2, "verbosity level")
	flag.Parse()

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	if *pretty {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}
	zerolog.SetGlobalLevel(zerolog.Level(*verbose))

	mux := handler.Mux()

	var err error
	if *addr == "" {
		err = cgi.Serve(mux)
	} else {
		err = http.ListenAndServe(*addr, mux)
	}
	log.Fatal().Err(err).Send()
}
