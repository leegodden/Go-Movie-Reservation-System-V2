package router

import (
	"net/http"
	"strings"

	"github.com/julienschmidt/httprouter"
)

// HTTPRouter wraps julienschmidt/httprouter to satisfy the Router interface.
type HTTPRouter struct {
	handler http.Handler
	router  func() *httprouter.Router
}

// NewHTTPRouter creates a new HTTPRouter wrapping the given httprouter.Router.
func NewHTTPRouter(handler http.Handler) *HTTPRouter {
	r := &HTTPRouter{handler: handler}
	r.router = func() *httprouter.Router {
		return r.handler.(*httprouter.Router)
	}
	return r
}

func (r *HTTPRouter) Name() string {
	return "HTTP Router"
}

func (r *HTTPRouter) Handle(method, path string, handler http.Handler) {
	allowed := []string{"head", "get", "post", "put", "patch", "delete", "options"}
	m := strings.ToLower(method)
	for _, a := range allowed {
		if a == m {
			r.router().Handler(method, path, handler)
			return
		}
	}
}

func (r *HTTPRouter) NotFound(handler http.Handler) {
	r.router().NotFound = handler
}

func (r *HTTPRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.handler.ServeHTTP(w, req)
}
