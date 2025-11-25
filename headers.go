package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_0) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/121.0",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
}

var acceptLanguages = []string{
	"en-US,en;q=0.9",
	"en-GB,en;q=0.9",
	"en-US,en;q=0.9,es;q=0.8",
	"en-US,en;q=0.9,fr;q=0.8",
	"en;q=0.8,es;q=0.7,fr;q=0.6",
}

var acceptEncodings = []string{
	"gzip, deflate, br",
	"gzip, deflate",
	"gzip, deflate, br, zstd",
}

func getRandomUserAgent() string {
	rand.Seed(time.Now().UnixNano())
	return userAgents[rand.Intn(len(userAgents))]
}

func getRandomAcceptLanguage() string {
	rand.Seed(time.Now().UnixNano())
	return acceptLanguages[rand.Intn(len(acceptLanguages))]
}

func getRandomAcceptEncoding() string {
	rand.Seed(time.Now().UnixNano())
	return acceptEncodings[rand.Intn(len(acceptEncodings))]
}

func SetBrowserHeaders(req *http.Request) {
	userAgent := getRandomUserAgent()
	req.Header.Set("User-Agent", userAgent)
	
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", getRandomAcceptLanguage())
	req.Header.Set("Accept-Encoding", getRandomAcceptEncoding())
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
	req.Header.Set("Sec-Ch-Ua", `"Not_A Brand";v="8", "Chromium";v="120", "Google Chrome";v="120"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	
	if referer := req.Header.Get("Referer"); referer == "" {
		req.Header.Set("Referer", fmt.Sprintf("%s://%s/", req.URL.Scheme, req.URL.Host))
	}
	
	req.Header.Set("DNT", "1")
	req.Header.Set("Connection", "keep-alive")
}

func SetAPIHeaders(req *http.Request) {
	req.Header.Set("User-Agent", getRandomUserAgent())
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", getRandomAcceptLanguage())
	req.Header.Set("Accept-Encoding", getRandomAcceptEncoding())
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Pragma", "no-cache")
}

type HeaderProfile int

const (
	BrowserProfile HeaderProfile = iota
	APIProfile
	MinimalProfile
)

func ApplyHeaders(req *http.Request, profile HeaderProfile) {
	switch profile {
	case BrowserProfile:
		SetBrowserHeaders(req)
	case APIProfile:
		SetAPIHeaders(req)
	case MinimalProfile:
		req.Header.Set("User-Agent", getRandomUserAgent())
		req.Header.Set("Accept", "*/*")
	}
}