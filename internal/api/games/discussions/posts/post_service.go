package posts

import (
	"errors"
	"fmt"

	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/achievements/dispatcher"
	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/sanitizer"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PostForm struct {
	Body           string
	OriginalPostID *uint
}

type PostWithUserDetails struct {
	schema.DiscussionPost
	User       user.BasicUserDetails `json:"user"`
	UserScore  int                   `json:"userScore"`
	ReplyCount int64                 `json:"replyCount"`
}

type PostWithScore struct {
	schema.DiscussionPost
	UserScore int `json:"userScore"`
}

func CreatePost(userID uint, discussionID uint, postForm PostForm) (*schema.DiscussionPost, error) {
	if !user.ExistsByID(userID) {
		return nil, fmt.Errorf("user not found")
	}
	post := schema.DiscussionPost{
		Body:           sanitizer.SanitizeHTML(postForm.Body),
		DiscussionID:   discussionID,
		CreatorID:      userID,
		OriginalPostID: postForm.OriginalPostID,
	}
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&post).Error; err != nil {
			return err
		}
		return activity.CreateNewActivityWithTx(tx, userID, activity.NewPost, map[string]interface{}{
			"discussionID": discussionID,
			"postID":       post.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	go func() {
		userPostsCount, err := GetPostCountForUser(userID)
		if err != nil {
			return
		}
		dispatcher.DispatchAchievementCheck(userID, achievements.ConditionTypePosts, userPostsCount)
	}()
	return &post, nil
}

func enrichPostsWithUsers(posts []schema.DiscussionPost, viewerID uint) ([]PostWithUserDetails, error) {
	if len(posts) == 0 {
		return []PostWithUserDetails{}, nil
	}
	postIDs := make([]uint, len(posts))
	userIDSet := make(map[uint]struct{}, len(posts))
	userIDs := make([]uint, 0, len(posts))
	for i, p := range posts {
		postIDs[i] = p.ID
		if _, ok := userIDSet[p.CreatorID]; !ok {
			userIDSet[p.CreatorID] = struct{}{}
			userIDs = append(userIDs, p.CreatorID)
		}
	}

	usersMap, err := user.GetBasicUserDetailsByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	scoresMap, err := GetScoresByUserAndPosts(viewerID, postIDs)
	if err != nil {
		return nil, err
	}
	replyCountsMap, err := GetReplyCountsForPosts(postIDs)
	if err != nil {
		return nil, err
	}

	postsWithUserDetails := make([]PostWithUserDetails, len(posts))
	for i, post := range posts {
		userDetails, ok := usersMap[post.CreatorID]
		if !ok {
			return nil, fmt.Errorf("user not found")
		}
		postsWithUserDetails[i] = PostWithUserDetails{
			DiscussionPost: post,
			User:           userDetails,
			UserScore:      scoresMap[post.ID],
			ReplyCount:     replyCountsMap[post.ID],
		}
	}
	return postsWithUserDetails, nil
}

func GetPostsForDiscussion(pageSize int, page int, discussionID uint, userID uint) ([]PostWithUserDetails, error) {
	posts, err := GetWithoutRepliesByDiscussionID(discussionID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	return enrichPostsWithUsers(posts, userID)
}

func GetPostReplies(pageSize int, page int, postID uint, userID uint) ([]PostWithUserDetails, error) {
	posts, err := GetRepliesForPost(postID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	return enrichPostsWithUsers(posts, userID)
}

func GetPostByID(id uint, userID uint) (*PostWithScore, error) {
	post, err := GetByID(id)
	if err != nil {
		return nil, err
	}
	scoreValue := 0
	if userID > 0 {
		score, err := GetScoreByUserAndPost(userID, post.ID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if score != nil {
			scoreValue = score.Score
		}
	}
	return &PostWithScore{
		DiscussionPost: *post,
		UserScore:      scoreValue,
	}, nil
}

func DeletePost(id uint, userID uint) error {
	post, err := GetByID(id)
	if err != nil {
		return err
	}
	if post.CreatorID != userID {
		return fmt.Errorf("user is not the creator of this post")
	}
	return Delete(post)
}

func UpdatePost(id uint, userID uint, postForm PostForm) (*schema.DiscussionPost, error) {
	post, err := GetByID(id)
	if err != nil {
		return nil, err
	}
	if post.CreatorID != userID {
		return nil, fmt.Errorf("user is not the creator of this post")
	}
	post.Body = sanitizer.SanitizeHTML(postForm.Body)
	if err := Update(post); err != nil {
		return nil, err
	}
	return post, nil
}

func ScorePost(userID uint, postID uint, score int) error {
	if _, err := GetByID(postID); err != nil {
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
		var existing schema.PostScore
		err := tx.Where("user_id = ? AND post_id = ?", userID, postID).First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err == nil {
			if err := tx.Where("user_id = ? AND post_id = ?", existing.UserID, existing.PostID).Delete(&existing).Error; err != nil {
				return err
			}
			if existing.Score == score {
				return nil
			}
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&schema.PostScore{
			PostID: postID,
			Score:  score,
			UserID: userID,
		}).Error
	})
}

func GetPostCountForUser(userID uint) (int64, error) {
	count, err := CountByUser(userID)
	if err != nil {
		return 0, err
	}
	return count, nil
}
