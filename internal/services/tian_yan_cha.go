package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"compress/gzip"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func FetchTianYanChaCheckAvailibility() (string, error) {
	url := config.TIAN_YAN_CHA

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	request, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	request.Header.Set("User-Agent", config.USER_AGENT)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")

	response, err := client.Do(request)

	if err != nil {
		return "", fmt.Errorf("请求失败: %v", err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	htmlContent := string(body)

	if strings.Contains(htmlContent, "根据相关法律规定，当前所在地区暂不支持访问") {
		return "根据相关法律规定，当前所在地区暂不支持访问 (请使用VPN或其他方式)", nil
	}

	return "", nil
}

func GetCompanyCode(companyName string) (string, error) {
	baseClient := &http.Client{
		Timeout: 15 * time.Second,
		Jar:     &model.MyCookieJar{},
	}

	homeReq, _ := http.NewRequest("GET", config.TIAN_YAN_CHA, nil)
	homeReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	if _, err := baseClient.Do(homeReq); err != nil {
		fmt.Printf("首页请求可能失败: %v\n", err)
	}

	encodedName := url.QueryEscape(companyName)
	searchURL := fmt.Sprintf(config.TIAN_YAN_CHA+config.TIAN_YAN_CHA_NSEARCH_KEY, encodedName)

	request, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	request.Header.Set("User-Agent", config.USER_AGENT)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	request.Header.Set("Accept-Encoding", "gzip, deflate, br")
	request.Header.Set("Connection", "keep-alive")
	request.Header.Set("Upgrade-Insecure-Requests", "1")
	request.Header.Set("Sec-Fetch-Dest", "document")
	request.Header.Set("Sec-Fetch-Mode", "navigate")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	request.Header.Set("Sec-Fetch-User", "?1")
	request.Header.Set("Cache-Control", "max-age=0")

	time.Sleep(time.Duration(rand.Intn(2000)+1000) * time.Millisecond)

	resp, err := baseClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("网络请求失败: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("请求失败，状态码: %d, 响应: %s", resp.StatusCode, string(body)[:200])
	}

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return "", fmt.Errorf("解压失败: %v", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	document, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return "", fmt.Errorf("解析HTML失败: %v", err)
	}

	targetLink := ""

	selectors := []string{
		`a.index_alink__zcia5.index_ishover__SeYzw.link-click`,
		`a[class*="index_alink"]`,
		`a.name`,
		`a[href*="/company/"]`,
	}

	for _, selector := range selectors {
		document.Find(selector).Each(func(i int, s *goquery.Selection) {
			if targetLink != "" {
				return
			}

			text := s.Text()
			if strings.Contains(text, companyName) {
				href, exists := s.Attr("href")
				if exists {
					re := regexp.MustCompile(`/company/(\d+)`)
					matches := re.FindStringSubmatch(href)
					if len(matches) > 1 {
						targetLink = matches[1]
					}
				}
			}
		})

		if targetLink != "" {
			break
		}
	}

	if targetLink == "" {
		return "", fmt.Errorf("未在页面中找到公司 '%s' 的链接", companyName)
	}

	return targetLink, nil
}
