package games

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/pagination"
	"gorm.io/gorm"
)

type GameForm struct {
	ID uint `json:"id"`
}

func verifyWebhookSecret(c *gin.Context) bool {
	expected := config.GetEnv("WEBHOOK_SECRET")
	if expected == "" {
		return false
	}
	provided := c.GetHeader("X-Secret")
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

// get games
func GetGamesHandler(c *gin.Context) {
	pageSize, page, err := pagination.Parse(c, 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	search := c.DefaultQuery("search", "")
	filters := c.QueryArray("filters")
	parsedFilters := make([]int, len(filters))
	for i, filter := range filters {
		parsedFilters[i], err = strconv.Atoi(filter)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid filter"})
			return
		}
	}
	sort := c.DefaultQuery("sort", "id.asc")
	games, err := GetGames(pageSize, page, parsedFilters, sort, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, games)
}

// get game by slug
func GetGameHandler(c *gin.Context) {
	slug := c.Param("slug")
	game, err := GetBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, game)
}

func GetGameShortInfoHandler(c *gin.Context) {
	slug := c.Param("slug")
	game, err := GetShortInfoBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Game not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, game)
}

func GameWebhookCreateHandler(c *gin.Context) {
	var gameForm GameForm
	if err := c.ShouldBindJSON(&gameForm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}
	if !verifyWebhookSecret(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid secret"})
		return
	}
	if err := CreateWebhookGame(int(gameForm.ID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func GameWebhookDeleteHandler(c *gin.Context) {
	var gameForm GameForm
	if err := c.ShouldBindJSON(&gameForm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}
	if !verifyWebhookSecret(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid secret"})
		return
	}
	if err := DeleteWebhookGame(int(gameForm.ID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}

func GameWebhookUpdateHandler(c *gin.Context) {
	var gameForm GameForm
	if err := c.ShouldBindJSON(&gameForm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request"})
		return
	}
	if !verifyWebhookSecret(c) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid secret"})
		return
	}
	if err := UpdateWebhookGame(int(gameForm.ID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "An error occurred"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
