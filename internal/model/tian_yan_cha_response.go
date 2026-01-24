package model

type TianYanChaResponse struct {
	Name                            string   `json:"name"`
	BusinessId                      string   `json:"business_id"`
	EmailAddress                    []string `json:"email_address"`
	WebsiteUrl                      string   `json:"website_url"`
	PhoneNumber                     string   `json:"phone_number"`
	OfficeAddress                   string   `json:"office_address"`
	RegistrationCapital             string   `json:"registration_capital"`
	NumberOfEmployees               string   `json:"number_of_employees"`
	ComplianceOfficerRepresentative string   `json:"compliance_officer_representative"`
	UnifiedSocialCreditIdentifier   string   `json:"unified_social_credit_identifier"`
	EstablishedDate                 string   `json:"established_date"`
	Industry                        string   `json:"industry"`
	CompanyScale                    string   `json:"company_scale"`
	Status                          string   `json:"status"`
	Introduction                    string   `json:"introduction"`
}
