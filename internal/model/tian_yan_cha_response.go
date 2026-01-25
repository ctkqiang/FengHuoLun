package model

// TianYanChaResponse 天眼查公司详情响应结构体
type TianYanChaResponse struct {
	// 公司名称
	Name string `json:"name" example:"小米科技有限责任公司"`
	// 业务ID
	BusinessId string `json:"business_id" example:"22822"`
	// 电子邮箱列表
	EmailAddress []string `json:"email_address" example:"['example@mi.com']"`
	// 官方网站
	WebsiteUrl string `json:"website_url" example:"http://www.mi.com"`
	// 联系电话
	PhoneNumber string `json:"phone_number" example:"010-60606666"`
	// 办公地址
	OfficeAddress string `json:"office_address" example:"北京市海淀区西二旗中路33号院"`
	// 注册资本
	RegistrationCapital string `json:"registration_capital" example:"185000万人民币"`
	// 员工人数
	NumberOfEmployees string `json:"number_of_employees" example:"1000-4999人"`
	// 法定代表人/负责人
	ComplianceOfficerRepresentative string `json:"compliance_officer_representative" example:"雷军"`
	// 统一社会信用代码
	UnifiedSocialCreditIdentifier string `json:"unified_social_credit_identifier" example:"91110108551417322R"`
	// 成立日期
	EstablishedDate string `json:"established_date" example:"2010-03-03"`
	// 所属行业
	Industry string `json:"industry" example:"科技推广和应用服务业"`
	// 公司规模
	CompanyScale string `json:"company_scale" example:"1000-4999人"`
	// 经营状态
	Status string `json:"status" example:"开业"`
	// 公司简介
	Introduction string `json:"introduction" example:"小米科技有限责任公司是一家专注于智能硬件和电子产品研发的移动互联网公司..."`
}
