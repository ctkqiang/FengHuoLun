package model

// ChaHaoBa 查号吧返回结果
type ChaHaoBa struct {
	CountyCode   string `json:"county_code"`
	ProvinceCode string `json:"province_code"`
	CityCode     string `json:"city_code"`
	AreaCode     string `json:"AreaCode"`
	Result       string `json:"result"`

	// 可选字段
	PhoneNumber string `json:"phone_number,omitempty"`
	Location    string `json:"location,omitempty"`
	Operator    string `json:"operator,omitempty"`
	Status      string `json:"status,omitempty"`
	Message     string `json:"message,omitempty"`
}

// APIResponse 通用的API响应结构
type CHBAPIResponse struct {
	Success bool     `json:"success"`
	Data    ChaHaoBa `json:"data"`
	Message string   `json:"message"`
	Code    int      `json:"code"`
}
