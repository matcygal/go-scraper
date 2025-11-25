package main

import (
	"fmt"
	"net/http"
	"strings"
)

type ScrapingError struct {
	URL        string
	StatusCode int
	Type       string
	Message    string
	Solution   string
}

func (e ScrapingError) Error() string {
	return fmt.Sprintf("%s: %s (URL: %s)", e.Type, e.Message, e.URL)
}

func DiagnoseError(url string, resp *http.Response, err error) ScrapingError {
	if err != nil {
		errStr := err.Error()
		switch {
		case strings.Contains(errStr, "timeout"):
			return ScrapingError{
				URL:      url,
				Type:     "Timeout",
				Message:  "Request timed out",
				Solution: "Increase timeout with -timeout flag",
			}
		case strings.Contains(errStr, "connection refused"):
			return ScrapingError{
				URL:      url,
				Type:     "Connection",
				Message:  "Connection refused",
				Solution: "Check if the server is up and accepting connections",
			}
		case strings.Contains(errStr, "no such host"):
			return ScrapingError{
				URL:      url,
				Type:     "DNS",
				Message:  "Host not found",
				Solution: "Verify the URL is correct",
			}
		case strings.Contains(errStr, "certificate"):
			return ScrapingError{
				URL:      url,
				Type:     "TLS",
				Message:  "TLS/SSL certificate error",
				Solution: "Server has certificate issues",
			}
		default:
			return ScrapingError{
				URL:      url,
				Type:     "Network",
				Message:  err.Error(),
				Solution: "Check network connectivity",
			}
		}
	}

	if resp != nil {
		switch resp.StatusCode {
		case 403:
			return ScrapingError{
				URL:        url,
				StatusCode: 403,
				Type:       "Forbidden",
				Message:    "Access forbidden",
				Solution:   "Check robots.txt or if authentication is required",
			}
		case 404:
			return ScrapingError{
				URL:        url,
				StatusCode: 404,
				Type:       "NotFound",
				Message:    "Page not found",
				Solution:   "Verify the URL exists",
			}
		case 429:
			return ScrapingError{
				URL:        url,
				StatusCode: 429,
				Type:       "RateLimit",
				Message:    "Too many requests",
				Solution:   "Reduce workers with -workers flag or add delays",
			}
		case 500, 502, 503, 504:
			return ScrapingError{
				URL:        url,
				StatusCode: resp.StatusCode,
				Type:       "ServerError",
				Message:    fmt.Sprintf("Server error %d", resp.StatusCode),
				Solution:   "Server is having issues, try again later",
			}
		case 401:
			return ScrapingError{
				URL:        url,
				StatusCode: 401,
				Type:       "Unauthorized",
				Message:    "Authentication required",
				Solution:   "This page requires login credentials",
			}
		default:
			if resp.StatusCode >= 400 {
				return ScrapingError{
					URL:        url,
					StatusCode: resp.StatusCode,
					Type:       "HTTPError",
					Message:    fmt.Sprintf("HTTP %d error", resp.StatusCode),
					Solution:   "Check the response for more details",
				}
			}
		}
	}

	return ScrapingError{
		URL:     url,
		Type:    "Unknown",
		Message: "Unknown error occurred",
		Solution: "Enable verbose mode for more details",
	}
}

func SuggestFixes(errors []ScrapingError) {
	errorCounts := make(map[string]int)
	for _, err := range errors {
		errorCounts[err.Type]++
	}

	fmt.Println("\n=== Error Summary ===")
	for errType, count := range errorCounts {
		fmt.Printf("%s errors: %d\n", errType, count)
	}

	fmt.Println("\n=== Suggested Fixes ===")
	
	if errorCounts["RateLimit"] > 0 {
		fmt.Println("• Rate limiting detected:")
		fmt.Println("  - Reduce workers: go run *.go -workers 2")
		fmt.Println("  - Add delays between requests")
		fmt.Println("  - Check robots.txt for crawl-delay")
	}

	if errorCounts["Timeout"] > 0 {
		fmt.Println("• Timeout issues:")
		fmt.Println("  - Increase timeout: go run *.go -timeout 60s")
		fmt.Println("  - Check if site is slow or overloaded")
	}

	if errorCounts["Forbidden"] > 0 {
		fmt.Println("• Access forbidden:")
		fmt.Println("  - Check robots.txt compliance")
		fmt.Println("  - Site may require authentication")
		fmt.Println("  - Your IP might be blocked")
	}

	if errorCounts["TLS"] > 0 {
		fmt.Println("• Certificate issues:")
		fmt.Println("  - Site has invalid SSL certificate")
		fmt.Println("  - May be self-signed or expired")
	}
}