package domain

import (
	"time"

	"gorm.io/gorm"
)

type ArticleStatus string

const (
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusEdited    ArticleStatus = "edited"
	ArticleStatusDeleted   ArticleStatus = "deleted"
)

type Article struct {
	ID          int64         `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedBy   Author        `gorm:"embedded;embeddedPrefix:created_by_" json:"created_by"`
	UpdatedBy   *Author       `gorm:"embedded;embeddedPrefix:updated_by_" json:"updated_by,omitempty"`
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
	CreatedBy   Author        `gorm:"embedded;embeddedPrefix:created_by_" json:"created_by"`
	UpdatedBy   *Author       `gorm:"embedded;embeddedPrefix:updated_by_" json:"updated_by,omitempty"`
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

// ArticleInput — новая статья. Cover и Video — уже загруженные файлы.
type ArticleInput struct {
	Title       string
	Description string
	Text        string
	Cover       *Media
	Video       *Media
}

// ArticleChanges — частичная правка статьи: nil = поле не меняется.
// Description можно очистить пустой строкой, Title и Text — нет.
type ArticleChanges struct {
	Title       *string
	Description *string
	Text        *string
	Cover       *Media
	Video       *Media
	RemoveCover bool
	RemoveVideo bool
}

const (
	MediaTypeImage = "image"
	MediaTypeVideo = "video"
)

type CommentStatus string

const (
	CommentStatusActive  CommentStatus = "active"
	CommentStatusDeleted CommentStatus = "deleted"
)

type Comment struct {
	ID        int64         `gorm:"primaryKey;autoIncrement" json:"id"`
	ArticleID int64         `gorm:"type:integer;not null" json:"article_id"`
	CreatedBy Author        `gorm:"embedded;embeddedPrefix:created_by_" json:"created_by"`
	UpdatedBy *Author       `gorm:"embedded;embeddedPrefix:updated_by_" json:"updated_by,omitempty"`
	ParentID  *int64        `gorm:"type:integer" json:"parent_id" swaggertype:"integer" extensions:"x-nullable,true"`
	Text      string        `gorm:"type:text;not null" json:"text"`
	Status    CommentStatus `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
	CreatedAt time.Time     `gorm:"type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt *time.Time    `gorm:"type:timestamptz" json:"updated_at,omitempty"`
	DeletedAt *time.Time    `gorm:"type:timestamptz" json:"deleted_at,omitempty"`
	Replies   []Comment     `gorm:"foreignKey:ParentID;references:ID" json:"replies,omitempty"`
}

// Колонки updated_by_* не NULL, поэтому у ни разу не изменённой записи GORM подставляет пустого автора.
// Обнуляем его после чтения и создания, чтобы в JSON updated_by не появлялся.
func emptyAuthorToNil(author **Author) {
	if *author != nil && (*author).EmployeeID == 0 {
		*author = nil
	}
}

func (a *Article) AfterFind(_ *gorm.DB) error {
	emptyAuthorToNil(&a.UpdatedBy)
	return nil
}

func (a *Article) AfterCreate(_ *gorm.DB) error {
	emptyAuthorToNil(&a.UpdatedBy)
	return nil
}

func (a *ArticlePreview) AfterFind(_ *gorm.DB) error {
	emptyAuthorToNil(&a.UpdatedBy)
	return nil
}

func (c *Comment) AfterFind(_ *gorm.DB) error {
	emptyAuthorToNil(&c.UpdatedBy)
	return nil
}

func (c *Comment) AfterCreate(_ *gorm.DB) error {
	emptyAuthorToNil(&c.UpdatedBy)
	return nil
}

// Author — автор на момент действия: ID сотрудника из auth-service, логин и имя из токена.
// Поле не называется ID: GORM считает любое поле ID первичным ключом, даже во вложенной структуре.
type Author struct {
	EmployeeID int64  `gorm:"not null;default:0" json:"employee_id"`
	Login      string `gorm:"type:varchar(255);not null;default:''" json:"login"`
	Name       string `gorm:"type:varchar(255);not null;default:''" json:"name"`
}
