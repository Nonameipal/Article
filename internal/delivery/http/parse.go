package http

import (
	"strconv"

	"Post/internal/errs"
)

func parseIDFromValue(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errs.ErrInvalidID
	}
	return id, nil
}
