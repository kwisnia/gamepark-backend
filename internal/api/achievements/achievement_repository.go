package achievements

import (
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetByID(id uint) (Achievement, error) {
	var achievement Achievement
	if err := database.DB.First(&achievement, id).Error; err != nil {
		return achievement, err
	}
	return achievement, nil
}

func GetNotCompletedAchievementsForType(userID uint, conditionType ConditionType) []Achievement {
	var achievements []Achievement

	if err := database.DB.Where("id NOT IN (?) AND condition_type = ?",
		database.DB.Table("achievement_completions").Select("achievement_id").Where("user_id = ?", userID), conditionType).
		Find(&achievements).Error; err != nil {
		return nil
	}
	return achievements
}

func CreateAchievementCompletion(userID uint, achievementID uint) (bool, error) {
	created := false
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		achievementCompletion := AchievementCompletion{
			UserID:        userID,
			AchievementID: achievementID,
		}
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&achievementCompletion)
		if res.Error != nil {
			return res.Error
		}
		created = res.RowsAffected > 0
		return nil
	})
	return created, err
}

func getAchievementsScoreForUser(userID uint) int {
	var score int
	if err := database.DB.Table("achievements").Select("COALESCE(SUM(points), 0) as score").
		Joins("INNER JOIN achievement_completions ON achievements.id = achievement_completions.achievement_id").
		Where("achievement_completions.user_id = ?", userID).Scan(&score).Error; err != nil {
		return 0
	}
	return score
}

func getAchievementsForUser(userID uint) ([]Achievement, error) {
	var achievements []Achievement
	if err := database.DB.Table("achievements").Select("achievements.*").
		Joins("INNER JOIN achievement_completions ON achievements.id = achievement_completions.achievement_id").
		Where("achievement_completions.user_id = ?", userID).Scan(&achievements).Error; err != nil {
		return nil, err
	}
	return achievements, nil
}
