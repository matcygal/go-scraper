package main

import (
	"bufio"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"
)

type RobotsCache struct {
	rules map[string]*RobotRules
	mu    sync.RWMutex
}

type RobotRules struct {
	userAgent    string
	disallowed   []string
	allowed      []string
	crawlDelay   time.Duration
	lastFetched  time.Time
}

func NewRobotsCache() *RobotsCache {
	return &RobotsCache{
		rules: make(map[string]*RobotRules),
	}
}

func (rc *RobotsCache) Get(baseURL string) (*RobotRules, bool) {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	rules, exists := rc.rules[baseURL]
	return rules, exists
}

func (rc *RobotsCache) Set(baseURL string, rules *RobotRules) {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.rules[baseURL] = rules
}

func ParseRobotsTxt(content string, userAgent string) *RobotRules {
	rules := &RobotRules{
		userAgent:  userAgent,
		disallowed: []string{},
		allowed:    []string{},
		crawlDelay: 0,
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	relevantSection := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		field := strings.ToLower(strings.TrimSpace(parts[0]))
		value := strings.TrimSpace(parts[1])

		switch field {
		case "user-agent":
			if strings.ToLower(value) == "*" || strings.ToLower(value) == strings.ToLower(userAgent) {
				relevantSection = true
			} else {
				relevantSection = false
			}
		case "disallow":
			if relevantSection && value != "" {
				rules.disallowed = append(rules.disallowed, value)
			}
		case "allow":
			if relevantSection && value != "" {
				rules.allowed = append(rules.allowed, value)
			}
		case "crawl-delay":
			if relevantSection {
				var delay float64
				if _, err := fmt.Sscanf(value, "%f", &delay); err == nil {
					rules.crawlDelay = time.Duration(delay * float64(time.Second))
				}
			}
		}
	}

	return rules
}

func (r *RobotRules) IsAllowed(path string) bool {
	for _, allowed := range r.allowed {
		if strings.HasPrefix(path, allowed) {
			return true
		}
	}

	for _, disallowed := range r.disallowed {
		if disallowed == "/" {
			return false
		}
		if strings.HasPrefix(path, disallowed) {
			return false
		}
	}

	return true
}

func GetBaseURL(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	return u.Scheme + "://" + u.Host, nil
}

func GetRobotsURL(baseURL string) string {
	return baseURL + "/robots.txt"
}