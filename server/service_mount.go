package server

import "net/http"

// ServiceMount is the primary handler served at ServicePath.
// Distinct from Route, which is for optional extra mux entries.
type ServiceMount struct {
	Path    ServicePath
	Handler http.Handler
}

// NewServiceMount builds a ServiceMount from a Connect (or other) mount path and handler.
func NewServiceMount(path string, handler http.Handler) *ServiceMount {
	return &ServiceMount{
		Path:    ServicePath(path),
		Handler: handler,
	}
}
