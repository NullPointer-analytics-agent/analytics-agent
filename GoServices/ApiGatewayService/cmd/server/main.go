package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func newProxy(address string) *httputil.ReverseProxy {
	target, err := url.Parse(address)
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.FlushInterval = -1
	return proxy
}

func requireAuth(authURL string, next http.Handler) http.Handler {
	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if !strings.HasPrefix(token, "Bearer ") {
			http.Error(w, "authorization required", http.StatusUnauthorized)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, authURL+"/api/auth/me", nil)
		if err != nil {
			http.Error(w, "authorization error", http.StatusInternalServerError)
			return
		}
		req.Header.Set("Authorization", token)
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, "auth service unavailable", http.StatusBadGateway)
			return
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			http.Error(w, "access denied", resp.StatusCode)
			return
		}
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "auth service error", http.StatusBadGateway)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	port := getEnv("PORT", "8083")
	authURL := getEnv("AUTH_URL", "http://localhost:8080")
	orchestratorURL := getEnv("ORCHESTRATOR_URL", "http://localhost:8082")

	authProxy := newProxy(authURL)
	orchestratorProxy := newProxy(orchestratorURL)

	authProxy.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Del("Access-Control-Allow-Origin")
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle("/api/auth/", authProxy)
	mux.Handle("/api/chat", requireAuth(authURL, orchestratorProxy))
	mux.Handle("/api/chat/", requireAuth(authURL, orchestratorProxy))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"gateway"}`))
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           cors(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API Gateway started on :%s", port)
	log.Fatal(server.ListenAndServe())
}
