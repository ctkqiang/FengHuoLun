package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func ZhuaTaoFanChaxun() *model.ZhuataofanScraper {
	return &model.ZhuataofanScraper{
		BaseURL: config.ZHUA_TAO_FAN,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:       10,
				IdleConnTimeout:    30 * time.Second,
				DisableCompression: false,
				DisableKeepAlives:  false,
			},
		},
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

func Search(search *model.ZhuataofanScraper, query string) ([]model.SearchResult, error) {
	formData := url.Values{}
	formData.Set("mid", "1")
	formData.Set("dopost", "search")
	formData.Set("body", query)
	formData.Set("submit", "查询人员信息")

	searchURL := search.BaseURL + "/plus/advancedsearch.php"

	request, err := http.NewRequest("POST", searchURL, strings.NewReader(formData.Encode()))

	if err != nil {
		return nil, fmt.Errorf("创建请求失败：%v", err)
	}

	request.Header.Set("User-Agent", search.UserAgent)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	request.Header.Set("Origin", search.BaseURL)
	request.Header.Set("Referer", search.BaseURL+"/plus/chaxun.php")
	request.Header.Set("Connection", "keep-alive")

	response, err := search.HTTPClient.Do(request)

	if err != nil {
		return nil, fmt.Errorf("请求失败：%v", err)
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("意外的状态码：%d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)

	if err != nil {
		return nil, fmt.Errorf("读取响应失败：%v", err)
	}

	return search.ParseResults(body)
}
