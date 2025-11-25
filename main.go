package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// FetchResult holds the result of a webpage fetch operation
type FetchResult struct {
	URL      string
	Content  string
	Error    error
	Duration time.Duration
}

// Fetcher handles concurrent webpage fetching with timeout support
type Fetcher struct {
	timeout       time.Duration
	maxWorkers    int
	client        *http.Client
	cookieManager *CookieManager
	logger        *Logger
}

// NewFetcher creates a new Fetcher with specified timeout and worker count
func NewFetcher(timeout time.Duration, maxWorkers int) *Fetcher {
	return &Fetcher{
		timeout:       timeout,
		maxWorkers:    maxWorkers,
		cookieManager: NewCookieManager(),
		logger:        NewLogger(),
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				// Increased connection pool sizes for better concurrency
				MaxIdleConns:          1000,
				MaxIdleConnsPerHost:   100,
				MaxConnsPerHost:       0, // No limit on total connections per host
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
				// Enable HTTP/2 for better performance
				ForceAttemptHTTP2: true,
				// Optimize dialing
				DialContext: (&net.Dialer{
					Timeout:   30 * time.Second,
					KeepAlive: 30 * time.Second,
				}).DialContext,
				// Disable compression to reduce CPU overhead (can be toggled)
				DisableCompression: false,
			},
		},
	}
}

// FetchURL fetches a single URL with timeout and error handling
func (f *Fetcher) FetchURL(ctx context.Context, url string) FetchResult {
	start := time.Now()
	result := FetchResult{
		URL: url,
	}

	// Create request with context for cancellation support
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to create request: %w", err)
		result.Duration = time.Since(start)
		return result
	}

	// Apply browser headers to mimic real browser
	ApplyHeaders(req, BrowserProfile)
	
	// Add cookies if we have any for this domain
	if cookies, err := f.cookieManager.GetCookies(url); err == nil && len(cookies) > 0 {
		for _, cookie := range cookies {
			req.AddCookie(cookie)
		}
	}

	// Execute the request
	resp, err := f.client.Do(req)
	if err != nil {
		result.Error = fmt.Errorf("failed to fetch URL: %w", err)
		result.Duration = time.Since(start)
		f.logger.Error("Fetch failed for %s: %v", url, err)
		return result
	}
	defer resp.Body.Close()

	// Store any cookies we received
	HandleSetCookie(resp, f.cookieManager)

	// Check for non-2xx status codes
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		scrapingErr := DiagnoseError(url, resp, nil)
		result.Error = fmt.Errorf("HTTP %d: %s", resp.StatusCode, scrapingErr.Solution)
		result.Duration = time.Since(start)
		f.logger.Error("HTTP error for %s: %s", url, scrapingErr.Error())
		return result
	}

	// Read response body with size limit to prevent memory exhaustion
	const maxBodySize = 10 * 1024 * 1024 // 10MB limit
	limitedReader := io.LimitReader(resp.Body, maxBodySize)
	body, err := io.ReadAll(limitedReader)
	if err != nil {
		result.Error = fmt.Errorf("failed to read response body: %w", err)
		result.Duration = time.Since(start)
		return result
	}

	result.Content = string(body)
	result.Duration = time.Since(start)
	return result
}

// FetchMultiple fetches multiple URLs concurrently using a worker pool pattern
func (f *Fetcher) FetchMultiple(ctx context.Context, urls []string) []FetchResult {
	results := make([]FetchResult, len(urls))
	
	// Use buffered channel for better performance
	jobs := make(chan int, len(urls))
	var wg sync.WaitGroup

	// Start worker pool
	for w := 0; w < f.maxWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index] = f.FetchURL(ctx, urls[index])
			}
		}()
	}

	// Send jobs to workers
	for i := range urls {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	return results
}

// FetchMultipleWithProgress fetches URLs with real-time progress reporting
func (f *Fetcher) FetchMultipleWithProgress(ctx context.Context, urls []string, showProgress bool) []FetchResult {
	results := make([]FetchResult, len(urls))
	var completed atomic.Int32
	
	jobs := make(chan int, len(urls))
	var wg sync.WaitGroup

	// Progress reporter
	var progressDone chan struct{}
	if showProgress {
		progressDone = make(chan struct{})
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					current := completed.Load()
					fmt.Printf("\rProgress: %d/%d completed", current, len(urls))
				case <-progressDone:
					fmt.Printf("\rProgress: %d/%d completed\n", len(urls), len(urls))
					return
				}
			}
		}()
	}

	// Start worker pool
	for w := 0; w < f.maxWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				results[index] = f.FetchURL(ctx, urls[index])
				completed.Add(1)
			}
		}()
	}

	// Send jobs to workers
	for i := range urls {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	
	if showProgress {
		close(progressDone)
		time.Sleep(100 * time.Millisecond) // Give progress reporter time to finish
	}
	
	return results
}

// PrintResults displays the fetch results in a formatted way
func PrintResults(results []FetchResult, verbose bool) {
	successCount := 0
	failureCount := 0
	var errors []ScrapingError

	for i, result := range results {
		fmt.Printf("\n--- Result %d ---\n", i+1)
		fmt.Printf("URL: %s\n", result.URL)
		fmt.Printf("Duration: %v\n", result.Duration)

		if result.Error != nil {
			fmt.Printf("Status: FAILED\n")
			fmt.Printf("Error: %v\n", result.Error)
			failureCount++
			
			// Collect errors for analysis
			errors = append(errors, DiagnoseError(result.URL, nil, result.Error))
		} else {
			fmt.Printf("Status: SUCCESS\n")
			fmt.Printf("Content Length: %d bytes\n", len(result.Content))
			successCount++

			if verbose {
				// Print first 200 characters of content
				contentPreview := result.Content
				if len(contentPreview) > 200 {
					contentPreview = contentPreview[:200] + "..."
				}
				fmt.Printf("Content Preview:\n%s\n", contentPreview)
			}
		}
	}

	fmt.Printf("\n--- Summary ---\n")
	fmt.Printf("Total URLs: %d\n", len(results))
	fmt.Printf("Successful: %d\n", successCount)
	fmt.Printf("Failed: %d\n", failureCount)
	
	// Show error analysis if we had failures
	if len(errors) > 0 {
		SuggestFixes(errors)
	}
}

// ReadURLsFromFile reads URLs from a text file (one URL per line)
func ReadURLsFromFile(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	var urls []string
	scanner := bufio.NewScanner(file)
	
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	return urls, nil
}

func main() {
	timeout := flag.Duration("timeout", 30*time.Second, "Timeout for each request")
	workers := flag.Int("workers", 10, "Max concurrent workers")
	verbose := flag.Bool("verbose", false, "Show content preview")
	inputFile := flag.String("file", "", "Read URLs from text file")
	progress := flag.Bool("progress", false, "Show progress updates")
	crawl := flag.Bool("crawl", false, "Enable crawler mode with robots.txt")
	maxDepth := flag.Int("depth", 1, "Max crawl depth")
	diagnose := flag.Bool("diagnose", false, "Show detailed error diagnostics")
	flag.Parse()

	var urls []string
	var err error

	if *inputFile != "" {
		urls, err = ReadURLsFromFile(*inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
			os.Exit(1)
		}
	} else {
		urls = flag.Args()
	}

	if len(urls) == 0 {
		fmt.Println("Usage: go run main.go [options] <url1> <url2> ...")
		fmt.Println("   or: go run main.go [options] -file <urls.txt>")
		fmt.Println("\nOptions:")
		flag.PrintDefaults()
		fmt.Println("\nExamples:")
		fmt.Println("  go run main.go -timeout 10s -workers 3 https://example.com")
		fmt.Println("  go run main.go -file urls.txt -crawl -depth 2")
		os.Exit(1)
	}

	ctx := context.Background()
	startTime := time.Now()

	if *crawl {
		fmt.Printf("Crawling %d URLs (depth: %d, workers: %d)...\n", len(urls), *maxDepth, *workers)
		crawler := NewCrawler(*timeout, *workers, *maxDepth, true)
		crawlResults := crawler.CrawlMultiple(ctx, urls)
		
		fmt.Println("\n=== Crawl Results ===")
		for i, result := range crawlResults {
			fmt.Printf("\n[%d] %s\n", i+1, result.URL)
			if result.Error != nil {
				fmt.Printf("  Error: %v\n", result.Error)
			} else {
				fmt.Printf("  Links found: %d\n", len(result.Links))
				fmt.Printf("  Time: %v\n", result.Duration)
			}
		}
	} else {
		fmt.Printf("Fetching %d URLs (workers: %d)...\n", len(urls), *workers)
		fetcher := NewFetcher(*timeout, *workers)
		
		var results []FetchResult
		if *progress {
			results = fetcher.FetchMultipleWithProgress(ctx, urls, true)
		} else {
			results = fetcher.FetchMultiple(ctx, urls)
		}
		
		PrintResults(results, *verbose)
	}

	fmt.Printf("\nCompleted in %v\n", time.Since(startTime))
}