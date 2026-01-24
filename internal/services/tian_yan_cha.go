package services

import (
	"FengHuoLun/internal/config"
	"fmt"
	"io"
	"net/http"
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
	url := config.TIAN_YAN_CHA + config.TIAN_YAN_CHA_NSEARCH_KEY + companyName
	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	request.Header.Set("User-Agent", config.USER_AGENT)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")

	resp, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("网络请求失败: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		// 在这里常遇到 [419] 等状态码，所以.............
		return "", fmt.Errorf("请求失败，状态码: %d (可能触发了反爬机制)", resp.StatusCode)
	}

	document, err := goquery.NewDocumentFromReader(resp.Body)

	if err != nil {
		return "", fmt.Errorf("解析HTML失败: %v", err)
	}

	targetLink := ""

	document.Find(`a.index_alink__zcia5.index_ishover__SeYzw.link-click`).Each(func(i int, s *goquery.Selection) {
		if strings.Contains(s.Text(), companyName) {
			href, exists := s.Attr("href")
			if exists {
				targetLink = href
			}
		}
	})

	if targetLink == "" {
		document.Find("a").Each(func(i int, s *goquery.Selection) {
			if strings.Contains(s.Text(), companyName) {
				href, exists := s.Attr("href")
				if exists && targetLink == "" {
					targetLink = href
				}
			}
		})
	}

	if targetLink == "" {
		return "", fmt.Errorf("未在页面中找到公司 '%s' 的链接", companyName)
	}

	return targetLink, nil
}
