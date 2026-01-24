package model

type Response struct {
	Id             int           `json:"id"`
	IdentityNumber string        `json:"identity_number"`
	Name           string        `json:"name"`
	Level          CriminalLevel `json:"level"`
	Gender         Gender        `json:"gender"`
}
