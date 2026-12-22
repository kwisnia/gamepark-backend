//go:build ignore

package main

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not loaded (%v); using environment variables", err)
	}
	database.SetupDB()
	db := database.DB

	models := []any{
		&userschema.User{},
		&userschema.UserProfile{},
		&schema.AgeRatingOrganization{},
		&schema.AgeRating{},
		&schema.GameAgeRating{},
		&schema.ExternalGame{},
		&schema.CompanyLogo{},
		&schema.Company{},
		&schema.InvolvedCompany{},
		&schema.ReleaseRegion{},
		&schema.ReleaseDateCategory{},
		&schema.ReleaseDate{},
		&schema.PlatformLogo{},
		&schema.Platform{},
		&schema.Artwork{},
		&schema.GameCategory{},
		&schema.Cover{},
		&schema.Screenshot{},
		&schema.GameVideo{},
		&schema.Genre{},
		&schema.Game{},
		&schema.GameList{},
		&schema.GameCompletion{},
		&schema.GameReview{},
		&schema.ReviewHelpful{},
		&schema.GameDiscussion{},
		&schema.DiscussionScore{},
		&schema.DiscussionPost{},
		&schema.PostScore{},
		&achievements.Achievement{},
		&achievements.AchievementCompletion{},
		&userschema.Message{},
		&userschema.Following{},
		&userschema.UserFeatureUnlock{},
		&activity.UserActivity{},
	}

	for _, m := range models {
		if err := db.AutoMigrate(m); err != nil {
			log.Fatalf("AutoMigrate failed for %T: %v", m, err)
		}
	}

	sqlBytes, err := os.ReadFile("scripts/database/indexes.sql")
	if err != nil {
		log.Fatalf("Failed to read scripts/database/indexes.sql: %v", err)
	}
	for _, stmt := range splitSQLStatements(string(sqlBytes)) {
		if err := db.Exec(stmt).Error; err != nil {
			log.Fatalf("Failed to apply statement from indexes.sql (%s): %v", stmt, err)
		}
	}
	log.Println("Migration and index setup completed successfully")
}

func splitSQLStatements(sqlText string) []string {
	var stmts []string
	var cur strings.Builder
	inDollar := false
	for i := 0; i < len(sqlText); i++ {
		if i+1 < len(sqlText) && sqlText[i] == '$' && sqlText[i+1] == '$' {
			inDollar = !inDollar
			cur.WriteString("$$")
			i++
			continue
		}
		if sqlText[i] == ';' && !inDollar {
			if s := strings.TrimSpace(cur.String()); s != "" {
				stmts = append(stmts, s)
			}
			cur.Reset()
			continue
		}
		cur.WriteByte(sqlText[i])
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		stmts = append(stmts, s)
	}
	return stmts
}
