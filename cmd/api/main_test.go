package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServeAnswersHealthzAndStopsWithTheContext(t *testing.T) {
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, ln) }()

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+ln.Addr().String()+"/healthz", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || string(body) != `{"status":"ok"}` {
		t.Fatalf("healthz = %d %s", res.StatusCode, body)
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("serve did not return")
	}
}

func TestRunRefusesAnUnusableAddress(t *testing.T) {
	if err := run(context.Background(), "not-an-address"); err == nil {
		t.Fatal("want an error")
	}
}

func TestGetenv(t *testing.T) {
	t.Setenv("PO_TEST_VALUE", "")
	if getenv("PO_TEST_VALUE", "d") != "d" {
		t.Error("want the fallback")
	}
	t.Setenv("PO_TEST_VALUE", "v")
	if getenv("PO_TEST_VALUE", "d") != "v" {
		t.Error("want the value")
	}
}
