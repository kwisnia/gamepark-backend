package dashboard

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/pagination"
)

func GetActivitiesFromFollowedHandler(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	pageSize, page, err := pagination.Parse(c, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	activities, err := GetNewestActivitiesFromFollowedUsers(userID, pageSize, page)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, activities)
}
