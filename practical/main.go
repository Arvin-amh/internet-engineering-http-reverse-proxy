package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"web-programming/http-practical/internal/token"
)

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func main() {
	key, err := token.ReadKey(env("JWT_SECRET_FILE", ".secrets/jwt.key"))
	if err != nil {
		log.Fatal(err)
	}
	target, err := url.Parse(env("UPSTREAM_URL", "http://127.0.0.1:8081"))
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" ||
		target.User != nil || target.RawQuery != "" || target.Fragment != "" || (target.Path != "" && target.Path != "/") {
		log.Fatal("UPSTREAM_URL must be an http(s) origin without credentials, path or query")
	}
	server := &http.Server{
		Addr:              env("LISTEN_ADDR", "127.0.0.1:8080"),
		Handler:           newProxy(target, key),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	log.Printf("proxy listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
