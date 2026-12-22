package websocket

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/wsticket"
)

func IssueTicketHandler(c *gin.Context) {
	userID := c.GetUint("userID")
	userName := c.GetString("userName")
	ticket, err := wsticket.IssueTicket(userID, userName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to issue websocket ticket"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ticket": ticket})
}

func WebSockerConnectionHandler(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	_ = CreateConnection(c.Writer, c.Request, userID)
}
