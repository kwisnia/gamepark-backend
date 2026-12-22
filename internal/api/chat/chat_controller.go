package chat

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/pagination"
)

type MessageForm struct {
	Receiver uint   `json:"receiver"`
	Content  string `json:"content"`
}

func GetChatHistoryHandler(c *gin.Context) {
	otherUser := c.Param("user")
	userID := c.GetUint("userID")
	pageSize, page, err := pagination.Parse(c, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	messages, err := GetChatHistory(userID, otherUser, pageSize, page)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, messages)
}

func GetChatReceiversHandler(c *gin.Context) {
	userID := c.GetUint("userID")
	receivers, err := GetUsersChatReceivers(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, receivers)
}
