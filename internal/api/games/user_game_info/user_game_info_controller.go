package user_game_info

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetUserGameInfoHandler(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.GetUint("userID")
	gameUserInfo, err := GetUserGameInfo(slug, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gameUserInfo)
}
