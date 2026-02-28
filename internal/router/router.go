package router

import (
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
)

// Router is the interface all router implementations must satisfy.
type Router interface {
	NotFound(handler http.Handler)
	http.Handler
	Handle(method, path string, handler http.Handler)
	Name() string
}

// CreateRouter is a factory that returns a Router by name.
// Supported values: "httprouter", "nethttp".
// Returns nil for any unrecognised name.
func CreateRouter(routerName string) Router {
	switch strings.ToLower(routerName) {
	case "httprouter":
		return NewHTTPRouter(httprouter.New())
	case "nethttp":
		return NewNetHTTP(http.NewServeMux())
	default:
		return nil
	}
}
