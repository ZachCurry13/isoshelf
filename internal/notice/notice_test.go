package notice

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendPostsPlainTextAndHidesTheAddressInErrors(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = r.Method + " " + string(b)
	}))
	if err := Send(context.Background(), srv.Client(), srv.URL+"/secret-topic", "3 updates"); err != nil || got != "POST 3 updates" {
		t.Errorf("got %q, %v", got, err)
	}
	srv.Close()
	err := Send(context.Background(), nil, srv.URL+"/secret-topic", "x")
	if err == nil || strings.Contains(err.Error(), "secret-topic") {
		t.Errorf("error %v should exist and not hold the address", err)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	if err := Send(context.Background(), bad.Client(), bad.URL+"/secret-topic", "x"); err == nil || strings.Contains(err.Error(), "secret-topic") {
		t.Errorf("a 500 answer: %v", err)
	}
}
