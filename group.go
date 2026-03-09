package goapi

import "net/http"

type Group struct {
	prefix string
	router *Router
}

func (r *Router) Group(prefix string, fn func(*Group)) {
	fn(&Group{prefix: prefix, router: r})
}

func (g *Group) GET(path string, h http.HandlerFunc) {
	g.router.GET(g.prefix+path, h)
}

func (g *Group) POST(path string, h http.HandlerFunc) {
	g.router.POST(g.prefix+path, h)
}

func (g *Group) PUT(path string, h http.HandlerFunc) {
	g.router.PUT(g.prefix+path, h)
}

func (g *Group) DELETE(path string, h http.HandlerFunc) {
	g.router.DELETE(g.prefix+path, h)
}

func (g *Group) PATCH(path string, h http.HandlerFunc) {
	g.router.PATCH(g.prefix+path, h)
}
