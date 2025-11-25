package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("test content"))
	}))
	defer server.Close()

	fetcher := NewFetcher(5*time.Second, 1)
	ctx := context.Background()
	result := fetcher.FetchURL(ctx, server.URL)

	if result.Error != nil {
		t.Errorf("Expected no error, got: %v", result.Error)
	}

	if result.Content != "test content" {
		t.Errorf("Expected 'test content', got: %s", result.Content)
	}
}

func TestFetchURLTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte("delayed response"))
	}))
	defer server.Close()

	fetcher := NewFetcher(500*time.Millisecond, 1)
	ctx := context.Background()
	result := fetcher.FetchURL(ctx, server.URL)

	if result.Error == nil {
		t.Error("Expected timeout error, got nil")
	}
}

func TestFetchURLWithHeaders(t *testing.T) {
	var capturedHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedHeaders = r.Header
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}))
	defer server.Close()

	fetcher := NewFetcher(5*time.Second, 1)
	ctx := context.Background()
	fetcher.FetchURL(ctx, server.URL)

	if capturedHeaders.Get("User-Agent") == "" {
		t.Error("Expected User-Agent header to be set")
	}

	if capturedHeaders.Get("Accept") == "" {
		t.Error("Expected Accept header to be set")
	}
}

func TestFetchURLNon200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	fetcher := NewFetcher(5*time.Second, 1)
	ctx := context.Background()
	result := fetcher.FetchURL(ctx, server.URL)

	if result.Error == nil {
		t.Error("Expected error for 404 status, got nil")
	}
}

func TestFetchMultiple(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("content"))
	}))
	defer server.Close()

	urls := []string{server.URL, server.URL, server.URL}
	fetcher := NewFetcher(5*time.Second, 2)
	ctx := context.Background()
	results := fetcher.FetchMultiple(ctx, urls)

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	for i, result := range results {
		if result.Error != nil {
			t.Errorf("Result %d: unexpected error: %v", i, result.Error)
		}
		if result.Content != "content" {
			t.Errorf("Result %d: expected 'content', got '%s'", i, result.Content)
		}
	}
}

func TestCookieManager(t *testing.T) {
	cm := NewCookieManager()
	testURL := "http://example.com"
	
	cookie := &http.Cookie{
		Name:  "session",
		Value: "abc123",
		Path:  "/",
	}

	err := cm.SetCookie(testURL, cookie)
	if err != nil {
		t.Errorf("Failed to set cookie: %v", err)
	}

	cookies, err := cm.GetCookies(testURL)
	if err != nil {
		t.Errorf("Failed to get cookies: %v", err)
	}

	if len(cookies) != 1 {
		t.Errorf("Expected 1 cookie, got %d", len(cookies))
	}

	if cookies[0].Name != "session" || cookies[0].Value != "abc123" {
		t.Errorf("Cookie mismatch: got %s=%s", cookies[0].Name, cookies[0].Value)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(100 * time.Millisecond)
	host := "example.com"
	delay := 100 * time.Millisecond

	start := time.Now()
	rl.Wait(host, delay)
	rl.Wait(host, delay)
	elapsed := time.Since(start)

	if elapsed < delay {
		t.Errorf("Rate limiter didn't wait long enough: %v", elapsed)
	}
}

func TestParseRobotsTxt(t *testing.T) {
	content := `User-agent: *
Disallow: /admin
Allow: /public
Crawl-delay: 2`

	rules := ParseRobotsTxt(content, "TestBot")

	if len(rules.disallowed) != 1 || rules.disallowed[0] != "/admin" {
		t.Errorf("Expected /admin to be disallowed, got: %v", rules.disallowed)
	}

	if len(rules.allowed) != 1 || rules.allowed[0] != "/public" {
		t.Errorf("Expected /public to be allowed, got: %v", rules.allowed)
	}

	if rules.crawlDelay != 2*time.Second {
		t.Errorf("Expected crawl delay of 2s, got: %v", rules.crawlDelay)
	}
}

func TestRobotRulesIsAllowed(t *testing.T) {
	rules := &RobotRules{
		disallowed: []string{"/admin", "/private"},
		allowed:    []string{"/public"},
	}

	tests := []struct {
		path     string
		expected bool
	}{
		{"/public/page", true},
		{"/admin/page", false},
		{"/private/data", false},
		{"/other/page", true},
	}

	for _, test := range tests {
		result := rules.IsAllowed(test.path)
		if result != test.expected {
			t.Errorf("IsAllowed(%s) = %v, expected %v", test.path, result, test.expected)
		}
	}
}

func TestDiagnoseError(t *testing.T) {
	tests := []struct {
		statusCode int
		errType    string
	}{
		{403, "Forbidden"},
		{404, "NotFound"},
		{429, "RateLimit"},
		{500, "ServerError"},
		{401, "Unauthorized"},
	}

	for _, test := range tests {
		resp := &http.Response{StatusCode: test.statusCode}
		err := DiagnoseError("http://example.com", resp, nil)
		
		if err.Type != test.errType {
			t.Errorf("Expected error type %s for status %d, got %s", test.errType, test.statusCode, err.Type)
		}
	}
}

func TestHeaderProfiles(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://example.com", nil)
	
	ApplyHeaders(req, BrowserProfile)
	if req.Header.Get("User-Agent") == "" {
		t.Error("BrowserProfile should set User-Agent")
	}
	
	req2, _ := http.NewRequest("GET", "http://example.com", nil)
	ApplyHeaders(req2, APIProfile)
	if req2.Header.Get("X-Requested-With") == "" {
		t.Error("APIProfile should set X-Requested-With")
	}
}