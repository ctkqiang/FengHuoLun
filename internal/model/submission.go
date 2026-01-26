package model

type ScammerSubmission struct {
	Id                 *int64  `json:"id"`
	ScammerName        *string `json:"scammer_name"`
	ScammerPhoneNumber *string `json:"scammer_phone_number"`
	Description        *string `json:"description"`
}
