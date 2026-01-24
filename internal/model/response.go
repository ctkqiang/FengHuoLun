package model

type Response struct {
	Id             int           `json:"id"`
	IdentityNumber string        `json:"identity_number"`
	IdentityRegion string        `json:"identity_region"`
	Name           string        `json:"name"`
	Level          CriminalLevel `json:"level"`
	Gender         Gender        `json:"gender"`
}
