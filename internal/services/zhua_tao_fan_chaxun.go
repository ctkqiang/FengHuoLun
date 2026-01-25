package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"FengHuoLun/internal/utilities"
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
		UserAgent: config.USER_AGENT,
	}
}

func Search(search *model.ZhuataofanScraper, id string, name string) (*model.APIResponse, error) {
	formData := url.Values{}
	formData.Set("mid", "1")
	formData.Set("dopost", "search")

	var queryParts []string

	if id != "" {
		queryParts = append(queryParts, id)
	}

	if name != "" {
		queryParts = append(queryParts, name)
	}

	query := strings.Join(queryParts, " ")
	formData.Set("body", query)
	formData.Set("submit", "查询人员信息")

	searchURL := search.BaseURL + config.ZHUA_TAO_FAN_CHA_XUN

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

	searchResults, err := search.ParseResults(body)

	if err != nil {
		return nil, err
	}

	var responses []model.Response
	for i, r := range searchResults {
		res := model.Response{
			Id:             i,
			IdentityNumber: r.IDNumber,
			Name:           utilities.RemoveLevelFromTitle(r.Title),
			IdentityRegion: GetRegion(r.IDNumber),
		}

		// 推断性别
		if strings.Contains(r.Description, "性别：男") || strings.Contains(r.Description, "，男，") {
			res.Gender = model.MALE
		} else if strings.Contains(r.Description, "性别：女") || strings.Contains(r.Description, "，女，") {
			res.Gender = model.FEMALE
		}

		// 推断等级
		if strings.Contains(r.Title, "A级") {
			res.Level = model.A
		} else if strings.Contains(r.Title, "B级") {
			res.Level = model.B
		}

		responses = append(responses, res)
	}

	return &model.APIResponse{StatusCode: response.StatusCode, Data: responses}, nil
}
