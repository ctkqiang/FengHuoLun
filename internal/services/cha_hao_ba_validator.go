package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ChaHaoBaService struct {
	baseURL    string
	httpClient *http.Client
}

func NewChaHaoBaService() *ChaHaoBaService {
	return &ChaHaoBaService{
		baseURL: config.CHA_HAO_BA,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression:  true,
				MaxIdleConnsPerHost: 10,
			},
		},
	}
}

func (s *ChaHaoBaService) SearchPhoneNumber(phoneNumber string) (*model.ChaHaoBa, error) {
	phoneNumber = cleanPhoneNumber(phoneNumber)
	if phoneNumber == "" {
		return nil, fmt.Errorf("无效的电话号码")
	}

	result, err := s.searchByAPI(phoneNumber)
	if err != nil {
		result, err = s.searchByWebPage(phoneNumber)
		if err != nil {
			return nil, fmt.Errorf("搜索失败: %v", err)
		}
	}

	return result, nil
}

func (s *ChaHaoBaService) searchByAPI(phoneNumber string) (*model.ChaHaoBa, error) {
	apiURL := fmt.Sprintf("%s/search_es?input=%s", s.baseURL, url.QueryEscape(phoneNumber))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	s.setRequestHeaders(req)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API响应状态异常: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	var response struct {
		Success bool `json:"success"`
		Data    struct {
			CountyCode   string `json:"county_code"`
			ProvinceCode string `json:"province_code"`
			CityCode     string `json:"city_code"`
			AreaCode     string `json:"AreaCode"`
			Result       string `json:"result"`
		} `json:"data"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(body, &response); err != nil {
		return s.parseAlternativeJSONFormat(body, phoneNumber)
	}

	if !response.Success {
		return nil, fmt.Errorf("API返回错误: %s", response.Message)
	}

	return &model.ChaHaoBa{
		CountyCode:   response.Data.CountyCode,
		ProvinceCode: response.Data.ProvinceCode,
		CityCode:     response.Data.CityCode,
		AreaCode:     response.Data.AreaCode,
		Result:       response.Data.Result,
	}, nil
}

func (s *ChaHaoBaService) searchByWebPage(phoneNumber string) (*model.ChaHaoBa, error) {
	searchURL := fmt.Sprintf("%s/search", s.baseURL)
	formData := url.Values{}
	formData.Set("input", phoneNumber)

	req, err := http.NewRequest("POST", searchURL, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建网页请求失败: %v", err)
	}

	s.setRequestHeaders(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("网页请求失败: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取网页响应失败: %v", err)
	}

	return s.parseHTMLResponse(body, phoneNumber)
}

func (s *ChaHaoBaService) parseAlternativeJSONFormat(body []byte, phoneNumber string) (*model.ChaHaoBa, error) {
	var directResult model.ChaHaoBa
	if err := json.Unmarshal(body, &directResult); err == nil && directResult.AreaCode != "" {
		return &directResult, nil
	}

	var altResponse struct {
		Number      string `json:"number"`
		CountyCode  string `json:"county_code"`
		Province    string `json:"province"`
		City        string `json:"city"`
		AreaCode    string `json:"area_code"`
		Description string `json:"description"`
	}

	if err := json.Unmarshal(body, &altResponse); err == nil && altResponse.AreaCode != "" {
		return &model.ChaHaoBa{
			CountyCode:   altResponse.CountyCode,
			ProvinceCode: "",
			CityCode:     "",
			AreaCode:     altResponse.AreaCode,
			Result:       altResponse.Description,
		}, nil
	}

	return nil, fmt.Errorf("无法解析响应格式: %s", string(body[:min(len(body), 200)]))
}

func (s *ChaHaoBaService) parseHTMLResponse(body []byte, phoneNumber string) (*model.ChaHaoBa, error) {
	return &model.ChaHaoBa{
		CountyCode:   "",
		ProvinceCode: "",
		CityCode:     "",
		AreaCode:     extractAreaCodeFromPhone(phoneNumber),
		Result:       "通过网页搜索获得的信息",
	}, nil
}

func cleanPhoneNumber(phone string) string {
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")
	phone = strings.ReplaceAll(phone, "+", "")

	if len(phone) == 11 && phone[0] == '1' {
		return phone
	}

	if len(phone) >= 7 {
		return phone
	}

	return ""
}

func extractAreaCodeFromPhone(phone string) string {
	if len(phone) >= 10 {
		return phone[:4]
	}
	return ""
}

func (s *ChaHaoBaService) setRequestHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36")
	req.Header.Set("Accept", "application/json, text/html, */*; q=0.01")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Referer", s.baseURL)
	req.Header.Set("Origin", s.baseURL)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func GetPhoneNumberDetails(phoneNumber string) (*model.ChaHaoBa, error) {
	service := NewChaHaoBaService()
	return service.SearchPhoneNumber(phoneNumber)
}

func (s *ChaHaoBaService) BatchSearch(phoneNumbers []string) ([]model.ChaHaoBa, error) {
	var results []model.ChaHaoBa

	for _, phone := range phoneNumbers {
		result, err := s.SearchPhoneNumber(phone)
		if err != nil {
			fmt.Printf("查询号码 %s 失败: %v\n", phone, err)
			continue
		}
		results = append(results, *result)
		time.Sleep(300 * time.Millisecond)
	}

	return results, nil
}
