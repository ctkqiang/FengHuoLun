package services

import (
	"FengHuoLun/internal/config"
	"FengHuoLun/internal/model"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func GetPhoneNumberDetails(phoneNumber string) (*model.ChaHaoBa, error) {
	var result model.ChaHaoBa
	url := config.CHA_HAO_BA + config.CHA_HAO_BA_SEARCH + phoneNumber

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
