package api

import "net/http"

func (a App) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /health", a.Health)
	m.HandleFunc("GET /claims/summary", a.ClaimsSummary)
	return m
}
