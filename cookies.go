package main

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
)

type CookieManager struct {
	jars map[string]*cookiejar.Jar
	mu   sync.RWMutex
}

func NewCookieManager() *CookieManager {
	return &CookieManager{
		jars: make(map[string]*cookiejar.Jar),
	}
}

func (cm *CookieManager) GetJar(host string) *cookiejar.Jar {
	cm.mu.RLock()
	jar, exists := cm.jars[host]
	cm.mu.RUnlock()
	
	if exists {
		return jar
	}
	
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	jar, exists = cm.jars[host]
	if !exists {
		jar, _ = cookiejar.New(nil)
		cm.jars[host] = jar
	}
	
	return jar
}

func (cm *CookieManager) SetCookie(urlStr string, cookie *http.Cookie) error {
	u, err := url.Parse(urlStr)
	if err != nil {
		return err
	}
	
	jar := cm.GetJar(u.Host)
	jar.SetCookies(u, []*http.Cookie{cookie})
	return nil
}

func (cm *CookieManager) GetCookies(urlStr string) ([]*http.Cookie, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}
	
	jar := cm.GetJar(u.Host)
	return jar.Cookies(u), nil
}

func AddCommonCookies(req *http.Request) {
	cookies := []*http.Cookie{
		{
			Name:  "_ga",
			Value: generateGAID(),
			Path:  "/",
		},
		{
			Name:  "_gid",
			Value: generateGAID(),
			Path:  "/",
		},
	}
	
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
}

func generateGAID() string {
	return "GA1.2.1234567890.1234567890"
}

func HandleSetCookie(resp *http.Response, cm *CookieManager) {
	if cookies := resp.Cookies(); len(cookies) > 0 {
		for _, cookie := range cookies {
			cm.SetCookie(resp.Request.URL.String(), cookie)
		}
	}
}