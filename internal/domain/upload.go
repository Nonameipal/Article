package domain

import "io"

type UploadFile struct {
	Reader      io.Reader
	Filename    string
	Size        int64
	ContentType string
}
