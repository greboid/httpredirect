package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/csmith/envflag/v2"
	"github.com/csmith/slogflags"
)

var (
	targetHost   = flag.String("targethost", "", "Host to redirect to, if unset will use the requested host")
	targetPath   = flag.String("targetpath", "", "Path to redirect to, if unset will use the requested path")
	excludeQuery = flag.Bool("excludequery", false, "Ignore query params when redirecting")
	httpRedirect = flag.Bool("httpredirect", false, "Redirect to http rather than https")
	tempRedirect = flag.Bool("tempredirect", false, "Do a temporary redirect (307) rather than a permanent one (308)")
	port         = flag.Int("port", 8080, "Port to listen on")
)

func redirect(w http.ResponseWriter, req *http.Request) {
	var target string
	// Check if http or https
	if *httpRedirect {
		target += "http://"
	} else {
		target += "https://"
	}
	// Check what host to point at, defaulting to the requested host
	if len(*targetHost) == 0 {
		target += req.Host
	} else {
		target += *targetHost
	}
	// Check whether to redirect to a fixed path, or existing
	path := *targetPath
	if path == "" {
		path = req.URL.EscapedPath()
	} else if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path, fragment, hasFragment := strings.Cut(path, "#")
	target += path
	// Should we include the query parameters?
	if !*excludeQuery && len(req.URL.RawQuery) > 0 {
		_, query, hasQuery := strings.Cut(path, "?")
		switch {
		case !hasQuery:
			target += "?"
		case query != "" && !strings.HasSuffix(query, "&"):
			target += "&"
		}
		target += req.URL.RawQuery
	}
	if hasFragment {
		target += "#" + fragment
	}
	status := http.StatusPermanentRedirect
	if *tempRedirect {
		status = http.StatusTemporaryRedirect
	}
	slog.Debug("Redirecting", "from", req.Host+req.URL.RequestURI(), "to", target, "status", status)
	http.Redirect(w, req, target, status)
}

func main() {
	envflag.Parse()
	slogflags.Logger(slogflags.WithSetDefault(true))

	slog.Info("Starting server", "port", *port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", *port), http.HandlerFunc(redirect)); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
