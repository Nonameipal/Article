package dto

type MediaRequest struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type CreateArticleRequest struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	CoverURL    string         `json:"cover_url"`
	Text        string         `json:"text"`
	Media       []MediaRequest `json:"media,omitempty"`
}

type UpdateArticleRequest struct {
	Title       string         `json:"title"`
	Description string         `json:"description"`
	CoverURL    string         `json:"cover_url"`
	Text        string         `json:"text"`
	Media       []MediaRequest `json:"media,omitempty"`
}
