//go:build ignore

package main

import (
	"log"
	"strings"

	"github.com/joho/godotenv"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not loaded (%v); using environment variables", err)
	}
	database.SetupDB()
	db := database.DB
	iconBase := strings.TrimRight(strings.TrimSpace(config.GetEnv("UPLOAD_PUBLIC_URL")), "/")
	if iconBase == "" {
		iconBase = "https://gamepark-api.duckdns.org/uploads"
	}
	newAchievements := []achievements.Achievement{
		{
			Name:           "First review",
			Description:    "Write your first review",
			Icon:           iconBase + "/star-badge.svg",
			Points:         10,
			ConditionType:  achievements.ConditionTypeReviews,
			ConditionValue: 1,
		},
		{
			Name:           "First discussion",
			Description:    "Create your first discussion",
			ConditionType:  achievements.ConditionTypeDiscussions,
			Icon:           iconBase + "/bolt-badge.svg",
			Points:         10,
			ConditionValue: 1,
		},
		{
			Name:           "First helpful",
			Description:    "Mark someone's review as helpful for the first time",
			ConditionType:  achievements.ConditionTypeHelpfuls,
			Icon:           iconBase + "/heart-badge.svg",
			Points:         5,
			ConditionValue: 1,
		},
		{
			ConditionType:  achievements.ConditionTypeLists,
			Name:           "First list",
			Description:    "Create your first list",
			Icon:           iconBase + "/diamond-badge.svg",
			Points:         5,
			ConditionValue: 1,
		},
		{
			ConditionType:  achievements.ConditionTypePosts,
			Name:           "First post",
			Description:    "Write your first post",
			Icon:           iconBase + "/like-badge.svg",
			Points:         5,
			ConditionValue: 1,
		},
	}
	db.Create(&newAchievements)
}
