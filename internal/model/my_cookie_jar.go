package model

import (
	"net/http"
	"net/url"
	"sync"
)

type MyCookieJar struct {
	cookies []*http.Cookie
	mu      sync.RWMutex
}

func (j *MyCookieJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.cookies = append(j.cookies, cookies...)
}

func (j *MyCookieJar) Cookies(u *url.URL) []*http.Cookie {
	j.mu.RLock()
	defer j.mu.RUnlock()
	return j.cookies
}
