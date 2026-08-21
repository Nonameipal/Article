package domain

import "time"

type ArticleStatus string

const (
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusEdited    ArticleStatus = "edited"
	ArticleStatusDeleted   ArticleStatus = "deleted"
)

type Article struct {
	ID          int64         `json:"id"`
	CreatedBy   string        `json:"created_by"`
	UpdatedBy   *string       `json:"updated_by,omitempty"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	CoverURL    string        `json:"cover_url"`
	Text        string        `json:"text"`
	Status      ArticleStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   *time.Time    `json:"updated_at,omitempty"`
	Media       []Media       `json:"media,omitempty"`
	Comments    []Comment     `json:"comments,omitempty"`
}

type ArticlePreview struct {
	ID          int64         `json:"id"`
	CreatedBy   string        `json:"created_by"`
	UpdatedBy   *string       `json:"updated_by,omitempty"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	CoverURL    string        `json:"cover_url"`
	Status      ArticleStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdateFiles string        `json:"update_files"`
}

type Media struct {
	ID        int64     `json:"id"`
	ArticleID int64     `json:"article_id"`
	Type      string    `json:"type"`
	URL       string    `json:"url"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        int64      `json:"id"`
	ArticleID int64      `json:"article_id"`
	CreatedBy string     `json:"created_by"`
	UpdatedBy *string    `json:"updated_by,omitempty"`
	ParentID  *int64     `json:"parent_id,omitempty"`
	Text      string     `json:"text"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	DeletedAt *time.Time `json:"-"`
	Replies   []Comment  `json:"replies,omitempty"`
}
