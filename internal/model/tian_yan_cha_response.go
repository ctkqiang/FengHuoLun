package model

type TianYanChaResponse struct {
	BusinessId                      string  `json:"business_id"`
	EmailAddress                    string  `json:"email_address"`
	WebsiteUrl                      string  `json:"website_url"`
	PhoneNumber                     string  `json:"phone_number"`
	OfficeAddress                   string  `json:"office_address"`
	RegistrationCapital             float64 `json:"registration_capital"`
	NumberOfEmployees               int     `json:"number_of_employees"`
	ComplianceOfficerRepresentative string  `json:"compliance_officer_representative"`
	UnifiedSocialCreditIdentifier   string  `json:"unified_social_credit_identifier"`
}
