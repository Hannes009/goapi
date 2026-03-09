package goapi

import "net/http"

type Router struct {
	mux        *http.ServeMux
	middleware []func(http.Handler) http.Handler
}

func NewRouter() *Router {
	return &Router{
		mux: http.NewServeMux(),
	}
}

func (r *Router) Listen(addr string) error {
	return http.ListenAndServe(addr, r.chain(r.mux))
}
