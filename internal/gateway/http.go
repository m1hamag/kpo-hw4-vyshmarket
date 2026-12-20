package gateway

import (
	"embed"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

//go:embed docs/*
var docs embed.FS

func Handler(orders, payments string) http.Handler {
	mux := http.NewServeMux()
	for path, addr := range map[string]string{"/orders": orders, "/accounts": payments} {
		u, err := url.Parse(addr)
		if err != nil {
			log.Fatal(err)
		}
		proxy := httputil.NewSingleHostReverseProxy(u)
		mux.Handle(path, proxy)
		mux.Handle(path+"/", proxy)
	}
	for path, file := range map[string]string{"/swagger": "swagger.html", "/openapi.yaml": "openapi.yaml"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, docs, "docs/"+file) })
	}
	return mux
}
