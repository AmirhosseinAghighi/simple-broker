package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
)

func main() {
	userAddr := os.Getenv("USER_SERVICE_ADDR")
	if userAddr == "" {
		userAddr = "localhost:50051"
	}
	orderAddr := os.Getenv("ORDER_SERVICE_ADDR")
	if orderAddr == "" {
		orderAddr = "localhost:50052"
	}
	matchingAddr := os.Getenv("MATCHING_ENGINE_ADDR")
	if matchingAddr == "" {
		matchingAddr = "localhost:50053"
	}
	blockchainAddr := os.Getenv("BLOCKCHAIN_SERVICE_ADDR")
	if blockchainAddr == "" {
		blockchainAddr = "localhost:50054"
	}
	notifyAddr := os.Getenv("NOTIFICATION_SERVICE_ADDR")
	if notifyAddr == "" {
		notifyAddr = "localhost:8081"
	}
	stockAddr := os.Getenv("STOCK_SERVICE_ADDR")
	if stockAddr == "" {
		stockAddr = "localhost:50050"
	}

	// Ensure scheme for proxy targets
	userURL := mustParse("http://" + userAddr)
	stockURL := mustParse("http://" + stockAddr)
	orderURL := mustParse("http://" + orderAddr)
	matchingURL := mustParse("http://" + matchingAddr)
	blockchainURL := mustParse("http://" + blockchainAddr)
	notifyURL := mustParse("http://" + notifyAddr)

	http.Handle("/stocks", proxy(stockURL, "/stocks"))
	http.Handle("/stock/", proxy(stockURL, "/stock"))
	http.Handle("/auth/", proxy(userURL, "/auth"))
	http.Handle("/portfolio", proxy(blockchainURL, "/portfolio"))
	http.Handle("/portfolio/", proxy(blockchainURL, "/portfolio"))
	http.Handle("/order", proxy(orderURL, "/order"))
	http.Handle("/submit", proxy(matchingURL, "/submit"))
	http.Handle("/cancel", proxy(matchingURL, "/cancel"))
	http.Handle("/orderbook", proxy(matchingURL, "/orderbook"))
	http.Handle("/chain", proxy(blockchainURL, "/chain"))
	http.Handle("/verify", proxy(blockchainURL, "/verify"))
	http.Handle("/append", proxy(blockchainURL, "/append"))
	http.Handle("/ws", proxy(notifyURL, "/ws"))
	http.Handle("/health", proxy(notifyURL, "/health"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"service":"api-gateway","routes":["/stocks","/stock/","/auth/sign-in","/auth/me","/order","/orderbook","/chain","/verify","/ws"]}`))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("API Gateway listening on %s (stock=%s user=%s order=%s matching=%s blockchain=%s notify=%s)",
		port, stockAddr, userAddr, orderAddr, matchingAddr, blockchainAddr, notifyAddr)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func mustParse(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}

// proxy returns a ReverseProxy that forwards to target with the given path prefix (path is forwarded as-is).
func proxy(target *url.URL, pathPrefix string) *httputil.ReverseProxy {
	director := func(r *http.Request) {
		r.URL.Scheme = target.Scheme
		r.URL.Host = target.Host
		if r.URL.Path == "" {
			r.URL.Path = pathPrefix
		}
		if !strings.HasPrefix(r.URL.Path, "/") {
			r.URL.Path = "/" + r.URL.Path
		}
		r.Host = target.Host
	}
	return &httputil.ReverseProxy{Director: director}
}
