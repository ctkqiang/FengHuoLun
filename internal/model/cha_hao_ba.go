package model

type ChaHaoBa struct {
	CountyCode   string `json:"county_code"`
	ProvinceCode string `json:"province_code"`
	CityCode     string `json:"city_code"`
	AreaCode     string `json:"AreaCode"`
	Result       string `json:"result"`
}
