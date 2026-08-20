package errs

import "errors"

var (
	ErrInvalidRequestBody        = errors.New("invalid request body")
	ErrInvalidFieldValue         = errors.New("invalid field value")
	ErrInvalidID                 = errors.New("invalid id")
	ErrNotFound                  = errors.New("not found")
	ErrUserNotFound              = errors.New("user not found")
	ErrArticleNotFound           = errors.New("article not found")
	ErrCommentNotFound           = errors.New("comment not found")
	ErrInvalidToken              = errors.New("invalid token")
	ErrIncorrectUsernamePassword = errors.New("incorrect username or password")
	ErrAccessDenied              = errors.New("access denied")
	ErrParentCommentNotFound     = errors.New("parent comment not found")
	ErrParentArticleMismatch     = errors.New("parent comment belongs to another article")
)
