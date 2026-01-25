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
	searchURL := config.TIAN_YAN_CHA + config.TIAN_YAN_CHA_NSEARCH_KEY + encodedName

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
		if resp.StatusCode == 419 {
			return "", fmt.Errorf("触发天眼查安全验证 (419)，可能是由于访问过于频繁或 Session 失效，请稍后再试或更新 Cookie")
		}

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

	htmlContent, _ := document.Html()
	if strings.Contains(htmlContent, "tyc-captcha") || strings.Contains(htmlContent, "验证码") {
		return "", fmt.Errorf("触发天眼查验证码限制，请稍后再试或更换代理 (可能需要更精确的名称或触发了反爬) ")
	}

	if strings.Contains(htmlContent, "login") && strings.Contains(htmlContent, "登录") {
		fmt.Println("提示：页面可能要求登录，搜索结果可能受限")
	}

	targetLink := ""
	var firstCompanyID string

	selectors := []string{
		`a.index_alink__zcia5.index_ishover__SeYzw.link-click`,
		`a.name`,
		`a[class*="index_alink"]`,
		`a[href*="/company/"]`,
	}

	searchName := strings.TrimSpace(companyName)

	for _, selector := range selectors {
		document.Find(selector).Each(func(i int, s *goquery.Selection) {
			if targetLink != "" {
				return
			}

			href, exists := s.Attr("href")
			if !exists {
				return
			}

			re := regexp.MustCompile(`/company/(\d+)`)
			matches := re.FindStringSubmatch(href)
			if len(matches) <= 1 {
				return
			}
			currentID := matches[1]

			if firstCompanyID == "" {
				firstCompanyID = currentID
			}

			text := strings.TrimSpace(s.Text())

			if text == searchName || strings.ReplaceAll(text, " ", "") == strings.ReplaceAll(searchName, " ", "") {
				targetLink = currentID
				return
			}

			if strings.Contains(text, searchName) || strings.Contains(searchName, text) {
				targetLink = currentID
				return
			}
		})

		if targetLink != "" {
			break
		}
	}

	if targetLink == "" && firstCompanyID != "" {
		fmt.Printf("未找到精确匹配的公司名，尝试使用第一个搜索结果: %s\n", firstCompanyID)
		targetLink = firstCompanyID
	}

	if targetLink == "" || resp.StatusCode == 500 {
		return "", fmt.Errorf("未在页面中找到公司 '%s' 的链接 (可能需要更精确的名称或触发了反爬)", companyName)
	}

	return targetLink, nil
}

func GetCompanyDataFromTianYanCha(companyName string) (*model.APIResponse, error) {
	var emails []string

	companyId, err := GetCompanyCode(companyName)

	if err != nil {
		fmt.Printf("获取公司ID失败: %v\n", err)
		return nil, err
	}

	url := config.TIAN_YAN_CHA_COMPANY_ID_SEARCH + companyId

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	request.Header.Set("User-Agent", config.USER_AGENT)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	request.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("网络请求失败: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode == 419 {
		return nil, fmt.Errorf("触发天眼查安全验证 (419)，请稍后再试或更新 Cookie/User-Agent")
	}

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("意外的状态码: %d", response.StatusCode)
	}

	document, err := goquery.NewDocumentFromReader(response.Body)

	if err != nil {
		return nil, fmt.Errorf("解析HTML失败: %v", err)
	}

	detail := &model.TianYanChaResponse{}

	detail.Name = document.Find("h1.index_company-name__LqKlo .index_name__dz4jY").First().Text()
	detail.UnifiedSocialCreditIdentifier = document.Find("span.index_detail-credit-code__fH1Ny span").First().Text()
	detail.ComplianceOfficerRepresentative = document.Find("span.index_detail-text__Ac9Py").First().Text()

	phone := document.Find("span.index_detail-label__oRf2J:contains('电话：')")

	if phone.Length() > 0 {
		detail.PhoneNumber = phone.Parent().Find("span.link-hover-click").Text()
	}

	document.Find("a.index_detail-email__B_1Tq").Each(func(i int, s *goquery.Selection) {
		email := s.Text()

		if email != "" {
			emails = append(emails, email)
		}
	})

	detail.EmailAddress = emails
	detail.WebsiteUrl = document.Find("a.index_detail-website__n2yst").First().Text()

	address := document.Find("span.index_detail-label__oRf2J:contains('地址：')")
	if address.Length() > 0 {
		detail.OfficeAddress = address.Parent().Find("span.index_detail-address-moretext__9R_Z1").Text()
	}

	numberOfEmployees := document.Find("span.index_detail-label__oRf2J:contains('员工人数：')")
	if numberOfEmployees.Length() > 0 {
		detail.NumberOfEmployees = numberOfEmployees.Next().Text()
	}

	registrationCapital := document.Find("span.index_detail-label__oRf2J:contains('注册资本：')")
	if registrationCapital.Length() > 0 {
		detail.RegistrationCapital = registrationCapital.Next().Text()
	}

	return &model.APIResponse{
		StatusCode: response.StatusCode,
		Data:       CleanCompanyDetail(detail),
	}, nil
}

func CleanCompanyDetail(detail *model.TianYanChaResponse) *model.TianYanChaResponse {
	if detail == nil {
		return detail
	}

	clean := func(s string) string {
		s = strings.TrimSpace(s)
		s = strings.ReplaceAll(s, "\n", "")
		s = strings.ReplaceAll(s, "\t", "")
		s = strings.ReplaceAll(s, "  ", " ")
		return s
	}

	detail.Name = clean(detail.Name)
	detail.UnifiedSocialCreditIdentifier = clean(detail.UnifiedSocialCreditIdentifier)
	detail.ComplianceOfficerRepresentative = clean(detail.ComplianceOfficerRepresentative)
	detail.RegistrationCapital = clean(detail.RegistrationCapital)
	detail.EstablishedDate = clean(detail.EstablishedDate)
	detail.PhoneNumber = clean(detail.PhoneNumber)
	detail.WebsiteUrl = clean(detail.WebsiteUrl)
	detail.OfficeAddress = clean(detail.OfficeAddress)
	detail.Industry = clean(detail.Industry)
	detail.CompanyScale = clean(detail.CompanyScale)
	detail.NumberOfEmployees = clean(detail.NumberOfEmployees)
	detail.Status = clean(detail.Status)
	detail.Introduction = clean(detail.Introduction)

	for i, email := range detail.EmailAddress {
		detail.EmailAddress[i] = clean(email)
	}

	return detail
}
