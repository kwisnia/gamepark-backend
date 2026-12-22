package followers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/pagination"
)

func FollowUserHandler(c *gin.Context) {
	username := c.Param("userName")
	userID := c.MustGet("userID").(uint)
	err := FollowUser(userID, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
	})
}

func UnfollowUserHandler(c *gin.Context) {
	username := c.Param("userName")
	userID := c.MustGet("userID").(uint)
	err := UnfollowUser(userID, username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "ok",
	})
}

func GetUserFollowersHandler(c *gin.Context) {
	username := c.Param("userName")
	viewerID := c.GetUint("userID")
	pageSize, page, err := pagination.Parse(c, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	followers, err := GetUserFollowers(username, pageSize, page, viewerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, followers)
}

func GetUserFollowingHandler(c *gin.Context) {
	username := c.Param("userName")
	viewerID := c.GetUint("userID")
	pageSize, page, err := pagination.Parse(c, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	following, err := GetUserFollowing(username, pageSize, page, viewerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, following)
}

func CheckFollowConnectionHandler(c *gin.Context) {
	username := c.Param("userName")
	userID := c.MustGet("userID").(uint)
	following := CheckFollowConnection(userID, username)
	c.JSON(http.StatusOK, following)
}
