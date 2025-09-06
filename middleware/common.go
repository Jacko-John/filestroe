package middleware

import (
	"fmt"
	"net/http"
)

type MethodRouter struct {
	method string
}

func NewMethodRouter(method string) *MethodRouter {
	return &MethodRouter{method: method}
}

func (m *MethodRouter) Route(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// fmt.Println("[Info] in Route middleware")
		if r.Method != m.method {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			fmt.Printf("[Warn] unsupported method %s in URL %s\n", r.Method, r.URL.Path)
			return
		}
		next(w, r)
	}
}
