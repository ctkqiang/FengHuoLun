package model

type CardValidationResponse struct {
	Bank      string   `json:"bank"`
	CardType  string   `json:"cardType"`
	Key       string   `json:"key"`
	Messages  []string `json:"messages"`
	Validated bool     `json:"validated"`
	Stat      string   `json:"stat"`
}
