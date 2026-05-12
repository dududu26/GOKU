package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		targetPort := "4006" // Default ke Dashboard

		// Logika Routing Berdasarkan Subdomain
		if strings.HasPrefix(host, "app1") {
			targetPort = "12001" // Project user di Termux
		}

		target, _ := url.Parse("http://127.0.0.1:" + targetPort)
		proxy := httputil.NewSingleHostReverseProxy(target)
		
		// Set header agar Cloudflare mengenali request
		r.URL.Host = target.Host
		r.URL.Scheme = target.Scheme
		r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
		r.Host = target.Host

		proxy.ServeHTTP(w, r)
	})

	fmt.Println("🚀 OMNI Gateway UserLAnd Aktif di Port :4005")
	http.ListenAndServe(":4005", nil)
}
