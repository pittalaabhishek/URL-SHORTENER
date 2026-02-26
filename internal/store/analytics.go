package store

type Analytics struct {
	ShortURL   string `json:"short_url"`
	ClickCount int    `json:"click_count"`
}