package model

import "net/http"

type ZhuataofanScraper struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}
