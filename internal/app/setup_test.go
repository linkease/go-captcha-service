package app

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetupHealthCheckAcceptsHealthyHTTPAndTCP(t *testing.T) {
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status/health" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer httpServer.Close()

	grpcListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer grpcListener.Close()

	httpAddr := strings.TrimPrefix(httpServer.URL, "http://")
	if err := setupHealthCheck(httpAddr, grpcListener.Addr().String()); err != nil {
		t.Fatalf("healthy HTTP and TCP endpoints must pass: %v", err)
	}
}

func TestSetupHealthCheckRejectsUnhealthyHTTP(t *testing.T) {
	httpServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer httpServer.Close()

	grpcListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer grpcListener.Close()

	httpAddr := strings.TrimPrefix(httpServer.URL, "http://")
	if err := setupHealthCheck(httpAddr, grpcListener.Addr().String()); err == nil {
		t.Fatal("unhealthy HTTP endpoint must fail")
	}
}
