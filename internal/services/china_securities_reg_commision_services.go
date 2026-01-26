package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func GetCreditFromUserNameOrIdCard(laolaiName string) ([]model.ChinaSecuritiesRegulationCommisionResponse, error) {
	queryParams := model.QueryParams{
		ObjName:        laolaiName,
		RealCardnumber: "",
		Page: model.PageRequest{
			PageNo:   1,
			PageSize: 100,
		},
	}

	response, err := SendCSRCRequest(queryParams)

	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}

	return ConvertToSimplifiedResponse(response), nil
}

func SendCSRCRequest(params model.QueryParams) (*model.CSRCResponse, error) {
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("JSON序列化失败: %v", err)
	}

	request, err := http.NewRequest("POST", config.CHINA_SECURITIES_REGULATION_COMISSION, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	SetRequestHeaders(request)

	client := &http.Client{
		Timeout: config.TimeoutSeconds * time.Second,
	}

	resp, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("HTTP请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var csrcResp model.CSRCResponse
	if err := json.Unmarshal(body, &csrcResp); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	if csrcResp.Code != "200" {
		return nil, fmt.Errorf("API返回错误: %s - %s", csrcResp.Code, csrcResp.Msg)
	}

	return &csrcResp, nil
}

func SetRequestHeaders(req *http.Request) {
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://neris.csrc.gov.cn")
	req.Header.Set("Referer", "https://neris.csrc.gov.cn/shixinchaxun/searchResult")
	req.Header.Set("User-Agent", config.USER_AGENT)
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
}

func ConvertToSimplifiedResponse(csrcResp *model.CSRCResponse) []model.ChinaSecuritiesRegulationCommisionResponse {
	if csrcResp == nil || csrcResp.Data.PageList == nil {
		return []model.ChinaSecuritiesRegulationCommisionResponse{}
	}

	var simplifiedResponses []model.ChinaSecuritiesRegulationCommisionResponse

	for i, item := range csrcResp.Data.PageList {
		simplified := model.ChinaSecuritiesRegulationCommisionResponse{
			Id:          i + 1,
			Name:        item.ObjName,
			CardNumber:  item.CardNumber,
			PublishDate: item.PubDate,
			RecordTitle: item.DocTitle,
			Remark:      item.Remark,
		}
		simplifiedResponses = append(simplifiedResponses, simplified)
	}

	return simplifiedResponses
}

func GetCreditFromUserNameWithPagination(laolaiName string, pageNo, pageSize int) ([]model.ChinaSecuritiesRegulationCommisionResponse, *model.PageInfo, error) {
	queryParams := model.QueryParams{
		ObjName:        laolaiName,
		RealCardnumber: "",
		Page: model.PageRequest{
			PageNo:   pageNo,
			PageSize: pageSize,
		},
	}

	response, err := SendCSRCRequest(queryParams)
	if err != nil {
		return nil, nil, err
	}

	simplifiedResponses := ConvertToSimplifiedResponse(response)

	return simplifiedResponses, &response.Data.Page, nil
}

func FilterByCardNumberLast4(records []model.ChinaSecuritiesRegulationCommisionResponse, last4Digits string) []model.ChinaSecuritiesRegulationCommisionResponse {
	var filtered []model.ChinaSecuritiesRegulationCommisionResponse

	for _, record := range records {
		if len(record.CardNumber) >= 4 {
			actualLast4 := record.CardNumber[len(record.CardNumber)-4:]

			if actualLast4 == last4Digits {
				filtered = append(filtered, record)
			}
		}
	}

	return filtered
}

func GetCreditStatistics(records []model.ChinaSecuritiesRegulationCommisionResponse) map[string]interface{} {
	stats := make(map[string]interface{})
	stats["total_records"] = len(records)

	yearCount := make(map[string]int)
	cardNumberSet := make(map[string]bool)

	for _, record := range records {
		if len(record.PublishDate) >= 4 {
			year := record.PublishDate[:4]
			yearCount[year]++
		}

		cardNumberSet[record.CardNumber] = true
	}

	stats["unique_card_numbers"] = len(cardNumberSet)
	stats["records_by_year"] = yearCount

	return stats
}
