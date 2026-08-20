package dto

type CreateCommentRequest struct {
	Text     string `json:"text"`
	ParentID *int64 `json:"parent_id,omitempty"`
}

type UpdateCommentRequest struct {
	Text string `json:"text"`
}
