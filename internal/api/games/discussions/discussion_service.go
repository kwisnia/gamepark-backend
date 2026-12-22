package discussions

import (
	"errors"
	"fmt"

	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements/dispatcher"
	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/games"
	"github.com/kwisnia/inzynierka-backend/internal/api/games/discussions/posts"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/sanitizer"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DiscussionForm struct {
	Title string
	Body  string
}

type DiscussionListItemWithUserDetails struct {
	GameDiscussionListItem
	User       user.BasicUserDetails `json:"user"`
	UserScore  int                   `json:"userScore"`
	PostsCount int64                 `json:"postsCount"`
}

type DiscussionWithUserDetails struct {
	schema.GameDiscussion
	User       user.BasicUserDetails `json:"user"`
	UserScore  int                   `json:"userScore"`
	PostsCount int64                 `json:"postsCount"`
}

type DiscussionWithGameDetails struct {
	schema.GameDiscussion
	Game       games.GameListElement `json:"gameDetails"`
	UserScore  int                   `json:"userScore"`
	PostsCount int64                 `json:"postsCount"`
}

func CreateDiscussion(userID uint, game string, discussionForm DiscussionForm) (*schema.GameDiscussion, error) {
	if _, err := games.GetGameIDBySlug(game); err != nil {
		return nil, err
	}
	if !user.ExistsByID(userID) {
		return nil, fmt.Errorf("user not found")
	}
	discussion := schema.GameDiscussion{
		Title:     discussionForm.Title,
		Body:      sanitizer.SanitizeHTML(discussionForm.Body),
		Game:      game,
		CreatorID: userID,
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&discussion).Error; err != nil {
			return err
		}
		return activity.CreateNewActivityWithTx(tx, userID, activity.NewDiscussion, map[string]interface{}{
			"discussionID": discussion.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	go func() {
		userDiscussionCount, err := GetDiscussionCountForUser(userID)
		if err != nil {
			return
		}
		dispatcher.DispatchAchievementCheck(userID, achievements.ConditionTypeDiscussions, userDiscussionCount)
	}()
	return &discussion, nil
}

func GetDiscussionsForUser(pageSize int, page int, username string, userID uint) ([]DiscussionWithGameDetails, error) {
	creatorID, err := user.GetIDByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	offset := (page - 1) * pageSize
	discussions, err := GetByUserID(creatorID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	if len(discussions) == 0 {
		return []DiscussionWithGameDetails{}, nil
	}

	discIDs := make([]uint, len(discussions))
	slugSet := make(map[string]struct{}, len(discussions))
	slugs := make([]string, 0, len(discussions))
	for i, d := range discussions {
		discIDs[i] = d.ID
		if _, ok := slugSet[d.Game]; !ok {
			slugSet[d.Game] = struct{}{}
			slugs = append(slugs, d.Game)
		}
	}

	gamesMap, err := games.GetGameShortInfosBySlugs(slugs)
	if err != nil {
		return nil, err
	}
	scoresMap, err := GetScoresByUserAndDiscussions(userID, discIDs)
	if err != nil {
		return nil, err
	}
	postsCountsMap, err := posts.GetPostsCountsForDiscussions(discIDs)
	if err != nil {
		return nil, err
	}

	discussionsWithGameDetails := make([]DiscussionWithGameDetails, len(discussions))
	for i, discussion := range discussions {
		gameDetails, ok := gamesMap[discussion.Game]
		if !ok {
			return nil, gorm.ErrRecordNotFound
		}
		discussionsWithGameDetails[i] = DiscussionWithGameDetails{
			GameDiscussion: discussion,
			Game:           gameDetails,
			UserScore:      scoresMap[discussion.ID],
			PostsCount:     postsCountsMap[discussion.ID],
		}
	}
	return discussionsWithGameDetails, nil
}

func GetDiscussionShortInfo(discussionID uint) (*GameDiscussionListItem, error) {
	discussion, err := GetShortInfo(discussionID)
	if err != nil {
		return nil, err
	}
	return discussion, nil
}

func GetDiscussionWithGameDetails(discussionID uint, userID uint) (*DiscussionWithGameDetails, error) {
	discussion, err := GetByID(discussionID)
	if err != nil {
		return nil, err
	}
	game, err := games.GetGameShortInfoBySlug(discussion.Game)
	if err != nil {
		return nil, err
	}
	scoreValue := 0
	if userID > 0 {
		score, err := GetScoreByUserAndDiscussion(userID, discussion.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if score != nil {
			scoreValue = score.Score
		}
	}
	postsCount, err := posts.GetPostsCountForDiscussion(discussion.ID)
	if err != nil {
		return nil, err
	}
	return &DiscussionWithGameDetails{
		GameDiscussion: *discussion,
		Game:           game,
		UserScore:      scoreValue,
		PostsCount:     postsCount,
	}, nil
}

func GetDiscussionsForGame(pageSize int, page int, game string, userID uint) ([]DiscussionListItemWithUserDetails, error) {
	discussions, err := GetByGameSlug(game, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	if len(discussions) == 0 {
		return []DiscussionListItemWithUserDetails{}, nil
	}

	discIDs := make([]uint, len(discussions))
	userIDSet := make(map[uint]struct{}, len(discussions))
	userIDs := make([]uint, 0, len(discussions))
	for i, d := range discussions {
		discIDs[i] = d.ID
		if _, ok := userIDSet[d.CreatorID]; !ok {
			userIDSet[d.CreatorID] = struct{}{}
			userIDs = append(userIDs, d.CreatorID)
		}
	}

	usersMap, err := user.GetBasicUserDetailsByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	scoresMap, err := GetScoresByUserAndDiscussions(userID, discIDs)
	if err != nil {
		return nil, err
	}
	postsCountsMap, err := posts.GetPostsCountsForDiscussions(discIDs)
	if err != nil {
		return nil, err
	}

	discussionsWithUserDetails := make([]DiscussionListItemWithUserDetails, len(discussions))
	for i, discussion := range discussions {
		userDetails, ok := usersMap[discussion.CreatorID]
		if !ok {
			return nil, fmt.Errorf("user not found")
		}
		discussionsWithUserDetails[i] = DiscussionListItemWithUserDetails{
			GameDiscussionListItem: discussion,
			User:                   userDetails,
			UserScore:              scoresMap[discussion.ID],
			PostsCount:             postsCountsMap[discussion.ID],
		}
	}

	return discussionsWithUserDetails, nil
}

func GetDiscussionByID(id uint, userID uint) (*DiscussionWithUserDetails, error) {
	discussion, err := GetByID(id)
	if err != nil {
		return nil, err
	}
	userDetails := user.GetBasicUserDetailsByID(discussion.CreatorID)
	if userDetails == nil {
		return nil, fmt.Errorf("user not found")
	}
	scoreValue := 0
	if userID > 0 {
		score, err := GetScoreByUserAndDiscussion(userID, discussion.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if score != nil {
			scoreValue = score.Score
		}
	}
	postsCount, err := posts.GetPostsCountForDiscussion(discussion.ID)
	if err != nil {
		return nil, err
	}
	discussionWithUserDetails := DiscussionWithUserDetails{
		GameDiscussion: *discussion,
		User:           *userDetails,
		UserScore:      scoreValue,
		PostsCount:     postsCount,
	}
	return &discussionWithUserDetails, nil
}

func DeleteDiscussion(id uint, userID uint) error {
	discussion, err := GetByID(id)
	if err != nil {
		return err
	}
	if discussion.CreatorID != userID {
		return fmt.Errorf("user is not creator of discussion")
	}
	return Delete(discussion)
}

func ScoreDiscussion(userID uint, discussionID uint, score int) error {
	if _, err := GetByID(discussionID); err != nil {
		return err
	}
	if !user.ExistsByID(userID) {
		return fmt.Errorf("user not found")
	}
	if score > 0 {
		score = 1
	} else if score < 0 {
		score = -1
	} else {
		return nil
	}

	return database.DB.Transaction(func(tx *gorm.DB) error {
		var existing schema.DiscussionScore
		err := tx.Where("user_id = ? AND discussion_id = ?", userID, discussionID).First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil {
			if err := tx.Where("user_id = ? AND discussion_id = ?", existing.UserID, existing.DiscussionID).Delete(&existing).Error; err != nil {
				return err
			}
			if existing.Score == score {
				return nil
			}
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&schema.DiscussionScore{
			DiscussionID: discussionID,
			UserID:       userID,
			Score:        score,
		}).Error
	})
}

func DeleteScore(score *schema.DiscussionScore) error {
	return RemoveDiscussionScore(score)
}

func GetDiscussionCountForUser(userID uint) (int64, error) {
	count, err := CountByUser(userID)
	if err != nil {
		return 0, err
	}
	return count, nil
}
