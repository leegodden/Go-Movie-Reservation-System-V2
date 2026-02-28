package router

import (
	"net/http"
	"strings"
)

// NetHTTPRouter wraps the stdlib net/http.ServeMux to satisfy the Router interface.
type NetHTTPRouter struct {
	handler         http.Handler
	notFoundHandler http.Handler
	router          func() *http.ServeMux
}

// NewNetHTTP creates a new NetHTTPRouter wrapping the given ServeMux.
func NewNetHTTP(handler http.Handler) *NetHTTPRouter {
	r := &NetHTTPRouter{handler: handler}
	r.router = func() *http.ServeMux {
		return r.handler.(*http.ServeMux)
	}
	return r
}

func (r *NetHTTPRouter) Name() string {
	return "Net Http Router"
}

func (r *NetHTTPRouter) NotFound(handler http.Handler) {
	r.notFoundHandler = handler
}

func (r *NetHTTPRouter) Handle(method, path string, handler http.Handler) {
	allowed := []string{"head", "get", "post", "put", "patch", "delete", "options"}
	m := strings.ToLower(method)
	for _, a := range allowed {
		if a == m {
			r.router().Handle(path, http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if strings.ToLower(req.Method) != m {
					http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
					return
				}
				handler.ServeHTTP(w, req)
			}))
			return
		}
	}
}

func (r *NetHTTPRouter) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.handler.ServeHTTP(w, req)
}
