package dto

type CreateCommentRequest struct {
	Text     string `json:"text"`
	ParentID *int64 `json:"parent_id,omitempty" swaggertype:"integer" extensions:"x-nullable,true"`
}

type UpdateCommentRequest struct {
	Text string `json:"text"`
}
