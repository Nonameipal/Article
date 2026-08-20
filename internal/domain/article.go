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
	AuthorID    int64         `json:"author_id"`
	AuthorName  string        `json:"author_name"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Text        string        `json:"text"`
	Status      ArticleStatus `json:"status"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   *time.Time    `json:"updated_at,omitempty"`
	Media       []Media       `json:"media,omitempty"`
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
	UserID    int64      `json:"user_id"`
	ParentID  *int64     `json:"parent_id,omitempty"`
	Text      string     `json:"text"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	Replies   []Comment  `json:"replies,omitempty"`
}
