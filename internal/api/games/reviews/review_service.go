package reviews

import (
	"errors"
	"fmt"

	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements/dispatcher"
	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/games"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
)

type ReviewWithUserDetails struct {
	schema.GameReview
	User            user.BasicUserDetails `json:"user"`
	MarkedAsHelpful bool                  `json:"markedAsHelpful"`
}

type ReviewWithGameDetails struct {
	schema.GameReview
	Game            games.GameListElement `json:"gameDetails"`
	MarkedAsHelpful bool                  `json:"markedAsHelpful"`
}

type ReviewWithUserAndGameDetails struct {
	schema.GameReview
	User            user.BasicUserDetails `json:"user"`
	Game            games.GameListElement `json:"gameDetails"`
	MarkedAsHelpful bool                  `json:"markedAsHelpful"`
}

func CreateReview(userID uint, gameSlug string, form ReviewForm) (*schema.GameReview, error) {
	if _, err := games.GetGameIDBySlug(gameSlug); err != nil {
		return nil, err
	}
	if !user.ExistsByID(userID) {
		return nil, fmt.Errorf("user not found")
	}
	existing, err := GetByGameAndUser(gameSlug, userID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	isUpdate := err == nil && existing != nil
	var review *schema.GameReview

	txErr := database.DB.Transaction(func(tx *gorm.DB) error {
		if !isUpdate {
			review = &schema.GameReview{
				Game:             gameSlug,
				Creator:          userID,
				Rating:           form.Rating,
				Title:            form.Title,
				Body:             form.Body,
				ContainsSpoilers: form.ContainsSpoilers,
				PlatformID:       form.PlatformID,
				GameCompletionID: form.GameCompletionID,
			}
			if err := tx.Create(review).Error; err != nil {
				return err
			}
			return activity.CreateNewActivityWithTx(tx, userID, activity.NewReview, map[string]interface{}{
				"reviewID": review.ID,
			})
		}

		oldRating := existing.Rating
		existing.Rating = form.Rating
		existing.Title = form.Title
		existing.Body = form.Body
		existing.ContainsSpoilers = form.ContainsSpoilers
		existing.PlatformID = form.PlatformID
		existing.GameCompletionID = form.GameCompletionID
		review = existing

		if err := tx.Model(review).
			Select("Rating", "Title", "Body", "ContainsSpoilers", "PlatformID", "GameCompletionID").
			Updates(review).Error; err != nil {
			return err
		}
		if oldRating != form.Rating {
			if err := tx.Model(&schema.Game{}).
				Where("slug = ? AND rating_count > 0", gameSlug).
				Update("rating", gorm.Expr("(rating_count * rating - ? + ?) / rating_count", oldRating, form.Rating)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		return nil, txErr
	}

	if !isUpdate {
		go func() {
			userListCount, err := GetReviewCountForUser(userID)
			if err != nil {
				return
			}
			dispatcher.DispatchAchievementCheck(userID, achievements.ConditionTypeReviews, userListCount)
		}()
	}
	return review, nil
}

func GetReviewsForUser(pageSize int, page int, filters []int, username string, userID uint) ([]ReviewWithGameDetails, error) {
	targetUserID, err := user.GetIDByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	offset := (page - 1) * pageSize
	userReviews, err := GetByUserID(targetUserID, pageSize, offset, filters)
	if err != nil {
		return nil, err
	}
	if len(userReviews) == 0 {
		return []ReviewWithGameDetails{}, nil
	}

	reviewIDs := make([]uint, len(userReviews))
	slugSet := make(map[string]struct{}, len(userReviews))
	slugs := make([]string, 0, len(userReviews))
	for i, r := range userReviews {
		reviewIDs[i] = r.ID
		if _, ok := slugSet[r.Game]; !ok {
			slugSet[r.Game] = struct{}{}
			slugs = append(slugs, r.Game)
		}
	}

	gamesMap, err := games.GetGameShortInfosBySlugs(slugs)
	if err != nil {
		return nil, err
	}
	helpfulMap, err := GetHelpfulReviewIDsByUser(userID, reviewIDs)
	if err != nil {
		return nil, err
	}

	reviewsWithGameDetails := make([]ReviewWithGameDetails, len(userReviews))
	for i, review := range userReviews {
		gameDetails, ok := gamesMap[review.Game]
		if !ok {
			return nil, gorm.ErrRecordNotFound
		}
		reviewsWithGameDetails[i] = ReviewWithGameDetails{
			GameReview:      review,
			Game:            gameDetails,
			MarkedAsHelpful: helpfulMap[review.ID],
		}
	}
	return reviewsWithGameDetails, nil
}

func GetReviewsForGame(pageSize int, page int, filters []int, gameSlug string, userID uint) ([]ReviewWithUserDetails, error) {
	offset := (page - 1) * pageSize
	gameReviews, err := GetByGameSlug(gameSlug, pageSize, offset, filters)
	if err != nil {
		return nil, err
	}
	if len(gameReviews) == 0 {
		return []ReviewWithUserDetails{}, nil
	}

	reviewIDs := make([]uint, len(gameReviews))
	userIDSet := make(map[uint]struct{}, len(gameReviews))
	userIDs := make([]uint, 0, len(gameReviews))
	for i, r := range gameReviews {
		reviewIDs[i] = r.ID
		if _, ok := userIDSet[r.Creator]; !ok {
			userIDSet[r.Creator] = struct{}{}
			userIDs = append(userIDs, r.Creator)
		}
	}

	usersMap, err := user.GetBasicUserDetailsByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	helpfulMap, err := GetHelpfulReviewIDsByUser(userID, reviewIDs)
	if err != nil {
		return nil, err
	}

	reviewsWithUserDetails := make([]ReviewWithUserDetails, len(gameReviews))
	for i, review := range gameReviews {
		userDetails, ok := usersMap[review.Creator]
		if !ok {
			return nil, fmt.Errorf("user not found")
		}
		reviewsWithUserDetails[i] = ReviewWithUserDetails{
			GameReview:      review,
			User:            userDetails,
			MarkedAsHelpful: helpfulMap[review.ID],
		}
	}
	return reviewsWithUserDetails, nil
}

func GetUserGameReview(gameSlug string, userID uint) (*schema.GameReview, error) {
	review, err := GetByGameAndUser(gameSlug, userID)
	if err != nil {
		return nil, err
	}
	return review, nil
}

func GetReview(reviewID uint, userID uint) (*ReviewWithUserDetails, error) {
	review, err := GetByID(reviewID)
	if err != nil {
		return nil, err
	}
	userDetails := user.GetBasicUserDetailsByID(review.Creator)
	if userDetails == nil {
		return nil, fmt.Errorf("user not found")
	}
	_, err = GetHelpfulByUserAndReview(userID, review.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &ReviewWithUserDetails{
		GameReview:      *review,
		User:            *userDetails,
		MarkedAsHelpful: err == nil,
	}, nil
}

func DeleteReview(userID uint, gameSlug string) error {
	review, err := GetByGameAndUser(gameSlug, userID)
	if err != nil {
		return err
	}
	return Delete(review)
}

func MarkReviewAsHelpful(userID uint, reviewID uint) error {
	if !user.ExistsByID(userID) {
		return fmt.Errorf("user not found")
	}
	if _, err := GetByID(reviewID); err != nil {
		return fmt.Errorf("review not found")
	}
	if err := CreateHelpful(&schema.ReviewHelpful{
		ReviewID: reviewID,
		UserID:   userID,
	}); err != nil {
		return err
	}
	go func() {
		userHelpfulCount, err := GetHelpfulCountForUser(userID)
		if err != nil {
			return
		}
		dispatcher.DispatchAchievementCheck(userID, achievements.ConditionTypeHelpfuls, userHelpfulCount)
	}()
	return nil
}

func UnmarkReviewAsHelpful(userID uint, reviewID uint) error {
	if !user.ExistsByID(userID) {
		return fmt.Errorf("user not found")
	}
	if _, err := GetByID(reviewID); err != nil {
		return fmt.Errorf("review not found")
	}
	return RemoveHelpful(&schema.ReviewHelpful{
		ReviewID: reviewID,
		UserID:   userID,
	})
}

func GetReviewCountForUser(userID uint) (int64, error) {
	count, err := CountByUser(userID)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetHelpfulCountForUser(userID uint) (int64, error) {
	count, err := CountHelpfulByUser(userID)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func GetReviewWithGameDetailsById(reviewID uint, userID uint) (*ReviewWithGameDetails, error) {
	review, err := GetByID(reviewID)
	if err != nil {
		return nil, err
	}
	gameDetails, err := games.GetGameShortInfoBySlug(review.Game)
	if err != nil {
		return nil, err
	}
	_, err = GetHelpfulByUserAndReview(userID, review.ID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &ReviewWithGameDetails{
		GameReview:      *review,
		Game:            gameDetails,
		MarkedAsHelpful: err == nil,
	}, nil
}
