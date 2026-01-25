package model

// SearchResult 逃犯查询结果结构体
type SearchResult struct {
	// 标题
	Title string `json:"title" example:"B级通缉犯"`
	// 链接
	Link string `json:"link" example:"http://example.com/info"`
	// 描述/详情
	Description string `json:"description" example:"某某因涉嫌..."`
	// 分类
	Category string `json:"category" example:"通缉令"`
	// 分类URL
	CategoryURL string `json:"category_url" example:"http://example.com/category"`
	// 身份证号
	IDNumber string `json:"id_number" example:"110101199001011234"`
	// 姓名
	Name string `json:"name" example:"张三"`
}
