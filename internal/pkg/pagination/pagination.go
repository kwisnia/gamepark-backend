package pagination

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

const MaxPageSize = 100

// Parse extracts and validates pageSize and page query parameters.
// pageSize is clamped to MaxPageSize; values < 1 are rejected.
func Parse(c *gin.Context, defaultPageSize int) (pageSize int, page int, err error) {
	pageSize, err = strconv.Atoi(c.DefaultQuery("pageSize", strconv.Itoa(defaultPageSize)))
	if err != nil || pageSize < 1 {
		return 0, 0, fmt.Errorf("invalid page size")
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	page, err = strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return 0, 0, fmt.Errorf("invalid page")
	}
	return pageSize, page, nil
}
