package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func ValidateBankCard(cardNumber string) (*model.CardValidationResponse, error) {
	var result model.CardValidationResponse
	url := config.ZHI_FU_BAO + config.ZHI_FU_BAO_SEARCH_AND_VALIDATE + cardNumber

	response, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}

	return &result, nil
}
