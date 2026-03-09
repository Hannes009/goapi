package goapi

import "net/http"

func (r *Router) GET(path string, h http.HandlerFunc) {
	r.mux.HandleFunc("GET "+path, h)
}

func (r *Router) POST(path string, h http.HandlerFunc) {
	r.mux.HandleFunc("POST "+path, h)
}

func (r *Router) PUT(path string, h http.HandlerFunc) {
	r.mux.HandleFunc("PUT "+path, h)
}

func (r *Router) DELETE(path string, h http.HandlerFunc) {
	r.mux.HandleFunc("DELETE "+path, h)
}

func (r *Router) PATCH(path string, h http.HandlerFunc) {
	r.mux.HandleFunc("PATCH "+path, h)
}
