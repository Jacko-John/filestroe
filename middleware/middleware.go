package middleware

import "net/http"

type MiddlewareFunc func(http.HandlerFunc) http.HandlerFunc

type Middleware struct {
	handlerList []MiddlewareFunc
}

func (m *Middleware) Use(handler MiddlewareFunc) {
	m.handlerList = append(m.handlerList, handler)
}

func (m *Middleware) Wrap(method string, handler http.HandlerFunc) http.HandlerFunc {
	finalHandler := handler
	methodRouter := NewMethodRouter(method)
	for i := len(m.handlerList) - 1; i >= 0; i-- {
		finalHandler = m.handlerList[i](finalHandler)
	}
	finalHandler = methodRouter.Route(finalHandler)
	return finalHandler
}
