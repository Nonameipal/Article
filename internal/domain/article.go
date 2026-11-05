package domain

import (
	"time"
)

type ArticleStatus string

const (
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusEdited    ArticleStatus = "edited"
	ArticleStatusDeleted   ArticleStatus = "deleted"
)

type Article struct {
	ID          int64         `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedBy   string        `gorm:"type:varchar(255);not null" json:"created_by"`
	UpdatedBy   *string       `gorm:"type:varchar(255)" json:"updated_by,omitempty"`
	Title       string        `gorm:"type:varchar(255);not null" json:"title"`
	Description string        `gorm:"type:text;not null" json:"description"`
	CoverURL    string        `gorm:"type:varchar(255);default:''" json:"cover_url"`
	Text        string        `gorm:"type:text;not null" json:"text"`
	Status      ArticleStatus `gorm:"type:varchar(20);not null;default:'published'" json:"status"`
	CreatedAt   time.Time     `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   *time.Time    `gorm:"type:timestamptz" json:"updated_at,omitempty"`
	Media       []Media       `gorm:"foreignKey:ArticleID" json:"media,omitempty"`
	Comments    []Comment     `gorm:"foreignKey:ArticleID" json:"comments"`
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
}

type Media struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ArticleID int64      `gorm:"type:integer;not null" json:"article_id"`
	Type      string     `gorm:"type:varchar(10);not null" json:"type"`
	URL       string     `gorm:"type:text;not null" json:"url"`
	SortOrder int        `gorm:"type:integer;not null;default:1" json:"sort_order"`
	CreatedAt time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	DeletedAt *time.Time `gorm:"type:timestamptz" json:"-"`
}

func (Media) TableName() string {
	return "article_media"
}

type Comment struct {
	ID        int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	ArticleID int64      `gorm:"type:integer;not null" json:"article_id"`
	CreatedBy string     `gorm:"type:varchar(255);not null" json:"created_by"`
	UpdatedBy *string    `gorm:"type:varchar(255)" json:"updated_by,omitempty"`
	ParentID  *int64     `gorm:"type:integer" json:"parent_id" swaggertype:"integer" extensions:"x-nullable,true"`
	Text      string     `gorm:"type:text;not null" json:"text"`
	LikeCount int        `gorm:"->" json:"likes_count"`
	CreatedAt time.Time  `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt *time.Time `gorm:"type:timestamptz" json:"updated_at,omitempty"`
	DeletedAt *time.Time `gorm:"type:timestamptz" json:"-"`
	Replies   []Comment  `gorm:"foreignKey:ParentID;references:ID" json:"replies,omitempty"`
}

type CommentLike struct {
	CommentID int64     `gorm:"primaryKey;type:bigint;not null" json:"comment_id"`
	CreatedBy string    `gorm:"primaryKey;type:varchar(255);not null" json:"created_by"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (CommentLike) TableName() string {
	return "comment_likes"
}

type ArticleLike struct {
	ArticleID int64     `gorm:"primaryKey;type:bigint;not null" json:"article_id"`
	CreatedBy string    `gorm:"primaryKey;type:varchar(255);not null" json:"created_by"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ArticleLike) TableName() string {
	return "article_likes"
}
