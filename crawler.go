package main

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type Crawler struct {
	fetcher       *Fetcher
	robotsCache   *RobotsCache
	rateLimiter   *RateLimiter
	visited       map[string]bool
	visitedMu     sync.RWMutex
	maxDepth      int
	respectRobots bool
	userAgent     string
	logger        *Logger
	cookieManager *CookieManager
}

type CrawlResult struct {
	URL       string
	Depth     int
	Links     []string
	Content   string
	Error     error
	Allowed   bool
	Duration  time.Duration
func NewCrawler(timeout time.Duration, workers int, maxDepth int, respectRobots bool) *Crawler {
	userAgent := "WebCrawler/1.0"
	fetcher := NewFetcher(timeout, workers)
	return &Crawler{
		fetcher:       fetcher,
		robotsCache:   NewRobotsCache(),
		rateLimiter:   NewRateLimiter(1 * time.Second),
		visited:       make(map[string]bool),
		maxDepth:      maxDepth,
		respectRobots: respectRobots,
		userAgent:     userAgent,
		logger:        fetcher.logger,
		cookieManager: fetcher.cookieManager,
	}
}
	}
}

func (c *Crawler) isVisited(url string) bool {
	c.visitedMu.RLock()
	defer c.visitedMu.RUnlock()
	return c.visited[url]
}

func (c *Crawler) markVisited(url string) {
	c.visitedMu.Lock()
	defer c.visitedMu.Unlock()
	c.visited[url] = true
}

func (c *Crawler) checkRobots(targetURL string) (bool, time.Duration) {
	if !c.respectRobots {
		return true, 0
	}

	baseURL, err := GetBaseURL(targetURL)
	if err != nil {
		c.logger.Error("Failed to parse base URL: %v", err)
		return false, 0
	}

	rules, cached := c.robotsCache.Get(baseURL)
	if !cached {
		robotsURL := GetRobotsURL(baseURL)
		result := c.fetcher.FetchURL(context.Background(), robotsURL)
		
		if result.Error != nil {
			c.logger.Warning("Could not fetch robots.txt from %s, allowing by default", baseURL)
			rules = &RobotRules{
				userAgent:  c.userAgent,
				disallowed: []string{},
				allowed:    []string{},
				crawlDelay: 1 * time.Second,
			}
		} else {
			rules = ParseRobotsTxt(result.Content, c.userAgent)
		}
		
		c.robotsCache.Set(baseURL, rules)
		
		if rules.crawlDelay > 0 {
			c.rateLimiter.SetHostDelay(baseURL, rules.crawlDelay)
		}
	}

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return false, 0
	}

	return rules.IsAllowed(parsedURL.Path), rules.crawlDelay
}

func (c *Crawler) extractLinks(content string, baseURL string) []string {
	linkRegex := regexp.MustCompile(`href=["']([^"']+)["']`)
	matches := linkRegex.FindAllStringSubmatch(content, -1)
	
	var links []string
	for _, match := range matches {
		if len(match) > 1 {
			link := match[1]
			
			if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
				links = append(links, link)
			} else if strings.HasPrefix(link, "/") {
				base, err := url.Parse(baseURL)
				if err == nil {
					absoluteURL := base.Scheme + "://" + base.Host + link
					links = append(links, absoluteURL)
				}
			}
		}
	}
	
	return links
}

func (c *Crawler) CrawlURL(ctx context.Context, targetURL string, depth int) CrawlResult {
	result := CrawlResult{
		URL:   targetURL,
		Depth: depth,
		Links: []string{},
	}

	if c.isVisited(targetURL) {
		result.Error = fmt.Errorf("already visited")
		return result
	}

	if depth > c.maxDepth {
		result.Error = fmt.Errorf("max depth reached")
		return result
	}

	allowed, delay := c.checkRobots(targetURL)
	result.Allowed = allowed

	if !allowed {
		result.Error = fmt.Errorf("disallowed by robots.txt")
		c.logger.Info("Skipping %s (robots.txt)", targetURL)
		return result
	}

	baseURL, err := GetBaseURL(targetURL)
	if err != nil {
		result.Error = err
		return result
	}

	if delay > 0 {
		c.rateLimiter.Wait(baseURL, delay)
	} else {
		c.rateLimiter.Wait(baseURL, 1*time.Second)
	}

	c.markVisited(targetURL)

	start := time.Now()
	fetchResult := c.fetcher.FetchURL(ctx, targetURL)
	result.Duration = time.Since(start)

	if fetchResult.Error != nil {
		result.Error = fetchResult.Error
		c.logger.Error("Failed to fetch %s: %v", targetURL, fetchResult.Error)
		return result
	}

	result.Content = fetchResult.Content
	result.Links = c.extractLinks(fetchResult.Content, baseURL)

	c.logger.Success("Crawled %s (found %d links)", targetURL, len(result.Links))
	
	return result
}

func (c *Crawler) CrawlMultiple(ctx context.Context, urls []string) []CrawlResult {
	results := make([]CrawlResult, len(urls))
	
	for i, targetURL := range urls {
		results[i] = c.CrawlURL(ctx, targetURL, 0)
	}
	
	return results
}