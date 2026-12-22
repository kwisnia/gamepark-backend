package reviews

import (
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Save(r *schema.GameReview) error {
	return database.DB.Create(r).Error
}

func GetPageQuery(pageSize int, offset int, filters []int) *gorm.DB {
	query := database.DB.Preload("Platform").Model(&schema.GameReview{}).
		Limit(pageSize).Offset(offset).Order("created_at DESC")
	if len(filters) > 0 {
		query = query.Where("platform_id IN ?", filters)
	}
	return query
}

func GetByID(id uint) (*schema.GameReview, error) {
	var r schema.GameReview
	if err := database.DB.Preload("Platform").Where("id = ?", id).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func GetByIDs(ids []uint) (map[uint]schema.GameReview, error) {
	result := make(map[uint]schema.GameReview, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var list []schema.GameReview
	if err := database.DB.Preload("Platform").Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	for _, r := range list {
		result[r.ID] = r
	}
	return result, nil
}

func GetByGameSlug(slug string, pageSize int, offset int, filters []int) ([]schema.GameReview, error) {
	var r []schema.GameReview
	query := GetPageQuery(pageSize, offset, filters)
	if err := query.Where("game = ?", slug).Find(&r).Error; err != nil {
		return nil, err
	}
	return r, nil
}

func GetByUserID(userID uint, pageSize int, offset int, filters []int) ([]schema.GameReview, error) {
	var r []schema.GameReview
	query := GetPageQuery(pageSize, offset, filters)
	if err := query.Where("creator = ?", userID).Find(&r).Error; err != nil {
		return nil, err
	}
	return r, nil
}

func GetByGameAndUser(gameSlug string, userID uint) (*schema.GameReview, error) {
	var r schema.GameReview
	if err := database.DB.Preload("Platform").Preload("GameCompletion").Where("game = ? AND creator = ?", gameSlug, userID).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func CreateHelpful(r *schema.ReviewHelpful) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(r).Error
	})
}

func RemoveHelpful(r *schema.ReviewHelpful) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Where("user_id = ? AND review_id = ?", r.UserID, r.ReviewID).Delete(r).Error
	})
}

func GetHelpfulByUserAndReview(userID uint, reviewID uint) (*schema.ReviewHelpful, error) {
	var r schema.ReviewHelpful
	if err := database.DB.Where("user_id = ? AND review_id = ?", userID, reviewID).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func GetHelpfulReviewIDsByUser(userID uint, reviewIDs []uint) (map[uint]bool, error) {
	result := make(map[uint]bool, len(reviewIDs))
	if userID == 0 || len(reviewIDs) == 0 {
		return result, nil
	}
	var helpfulIDs []uint
	if err := database.DB.Model(&schema.ReviewHelpful{}).
		Select("review_id").
		Where("user_id = ? AND review_id IN ?", userID, reviewIDs).
		Find(&helpfulIDs).Error; err != nil {
		return nil, err
	}
	for _, id := range helpfulIDs {
		result[id] = true
	}
	return result, nil
}

func Delete(r *schema.GameReview) error {
	return database.DB.Transaction(func(tx *gorm.DB) error {
		return tx.Delete(r).Error
	})
}

func CountByUser(userID uint) (int64, error) {
	var count int64
	if err := database.DB.Model(&schema.GameReview{}).Where("creator = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func CountHelpfulByUser(userID uint) (int64, error) {
	var count int64
	if err := database.DB.Model(&schema.ReviewHelpful{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func GetNewestReviewsByUsers(userIDs []uint, pageSize int, offset int) ([]schema.GameReview, error) {
	var r []schema.GameReview
	query := GetPageQuery(pageSize, offset, []int{}).Where("creator IN ?", userIDs)
	if err := query.Find(&r).Error; err != nil {
		return nil, err
	}
	return r, nil
}
