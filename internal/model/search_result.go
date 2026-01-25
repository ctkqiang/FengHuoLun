package model

type SearchResult struct {
	Title       string `json:"title"`
	Link        string `json:"link"`
	Description string `json:"description"`
	Category    string `json:"category"`
	CategoryURL string `json:"category_url"`
	IDNumber    string `json:"id_number"`
	Name        string `json:"name"`
}
