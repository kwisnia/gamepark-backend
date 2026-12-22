package dashboard

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/kwisnia/inzynierka-backend/internal/api/dashboard/activity"
	"github.com/kwisnia/inzynierka-backend/internal/api/followers"
	"github.com/kwisnia/inzynierka-backend/internal/api/games"
	"github.com/kwisnia/inzynierka-backend/internal/api/games/discussions"
	"github.com/kwisnia/inzynierka-backend/internal/api/games/discussions/posts"
	"github.com/kwisnia/inzynierka-backend/internal/api/games/reviews"
	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"gorm.io/gorm"
)

type Activity struct {
	Type      activity.ActivityType `json:"type"`
	User      user.BasicUserDetails `json:"user"`
	Data      any                   `json:"data"`
	CreatedAt time.Time             `json:"createdAt"`
}

type parsedRawActivity struct {
	raw          activity.UserActivity
	reviewID     uint
	discussionID uint
	postID       uint
}

func appendUniqueUint(slice []uint, seen map[uint]struct{}, val uint) []uint {
	if _, ok := seen[val]; ok {
		return slice
	}
	seen[val] = struct{}{}
	return append(slice, val)
}

func appendUniqueString(slice []string, seen map[string]struct{}, val string) []string {
	if _, ok := seen[val]; ok {
		return slice
	}
	seen[val] = struct{}{}
	return append(slice, val)
}

func GetNewestActivitiesFromFollowedUsers(userID uint, pageSize int, page int) ([]Activity, error) {
	followedUsers, err := followers.GetAllFollowingsForUser(userID)
	if err != nil {
		return nil, err
	}
	if len(followedUsers) == 0 {
		return []Activity{}, nil
	}
	followedUsersIDs := make([]uint, len(followedUsers))
	for i, followedUser := range followedUsers {
		followedUsersIDs[i] = followedUser.Followed
	}
	activities, err := activity.GetActivitiesForUsers(followedUsersIDs, pageSize, page)
	if err != nil {
		return nil, err
	}
	if len(activities) == 0 {
		return []Activity{}, nil
	}

	userIDSet := make(map[uint]struct{}, len(activities))
	reviewIDSet := make(map[uint]struct{})
	discIDSet := make(map[uint]struct{})
	shortDiscIDSet := make(map[uint]struct{})
	postIDSet := make(map[uint]struct{})

	var userIDs, reviewIDs, discIDs, shortDiscIDs, postIDs []uint
	parsedItems := make([]parsedRawActivity, 0, len(activities))

	for _, ua := range activities {
		item := parsedRawActivity{raw: ua}
		switch ua.Activity {
		case activity.NewReview:
			var data activity.ReviewActivityData
			if err := json.Unmarshal(ua.ActivityData, &data); err != nil {
				return nil, err
			}
			item.reviewID = data.ReviewID
			reviewIDs = appendUniqueUint(reviewIDs, reviewIDSet, data.ReviewID)
		case activity.NewDiscussion:
			var data activity.DiscussionActivityData
			if err := json.Unmarshal(ua.ActivityData, &data); err != nil {
				return nil, err
			}
			item.discussionID = data.DiscussionID
			discIDs = appendUniqueUint(discIDs, discIDSet, data.DiscussionID)
		case activity.NewPost:
			var data activity.PostActivityData
			if err := json.Unmarshal(ua.ActivityData, &data); err != nil {
				return nil, err
			}
			item.discussionID = data.DiscussionID
			item.postID = data.PostID
			shortDiscIDs = appendUniqueUint(shortDiscIDs, shortDiscIDSet, data.DiscussionID)
			postIDs = appendUniqueUint(postIDs, postIDSet, data.PostID)
		default:
			continue
		}
		userIDs = appendUniqueUint(userIDs, userIDSet, ua.UserID)
		parsedItems = append(parsedItems, item)
	}

	usersMap, err := user.GetBasicUserDetailsByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	reviewsMap, err := reviews.GetByIDs(reviewIDs)
	if err != nil {
		return nil, err
	}
	discussionsMap, err := discussions.GetByIDs(discIDs)
	if err != nil {
		return nil, err
	}
	shortDiscussionsMap, err := discussions.GetShortInfosByIDs(shortDiscIDs)
	if err != nil {
		return nil, err
	}
	postsMap, err := posts.GetByIDs(postIDs)
	if err != nil {
		return nil, err
	}

	slugSet := make(map[string]struct{}, len(reviewsMap)+len(discussionsMap))
	var gameSlugs []string
	for _, r := range reviewsMap {
		gameSlugs = appendUniqueString(gameSlugs, slugSet, r.Game)
	}
	for _, d := range discussionsMap {
		gameSlugs = appendUniqueString(gameSlugs, slugSet, d.Game)
	}

	gamesMap, err := games.GetGameShortInfosBySlugs(gameSlugs)
	if err != nil {
		return nil, err
	}
	reviewHelpfulsMap, err := reviews.GetHelpfulReviewIDsByUser(userID, reviewIDs)
	if err != nil {
		return nil, err
	}
	discScoresMap, err := discussions.GetScoresByUserAndDiscussions(userID, discIDs)
	if err != nil {
		return nil, err
	}
	discPostCountsMap, err := posts.GetPostsCountsForDiscussions(discIDs)
	if err != nil {
		return nil, err
	}
	postScoresMap, err := posts.GetScoresByUserAndPosts(userID, postIDs)
	if err != nil {
		return nil, err
	}

	result := make([]Activity, 0, len(parsedItems))
	for _, item := range parsedItems {
		userDetails, ok := usersMap[item.raw.UserID]
		if !ok {
			continue
		}
		switch item.raw.Activity {
		case activity.NewReview:
			rev, ok := reviewsMap[item.reviewID]
			if !ok {
				continue
			}
			gameDetails, ok := gamesMap[rev.Game]
			if !ok {
				continue
			}
			result = append(result, Activity{
				Type:      item.raw.Activity,
				User:      userDetails,
				CreatedAt: item.raw.CreatedAt,
				Data: map[string]interface{}{
					"review": &reviews.ReviewWithGameDetails{
						GameReview:      rev,
						Game:            gameDetails,
						MarkedAsHelpful: reviewHelpfulsMap[rev.ID],
					},
				},
			})
		case activity.NewDiscussion:
			disc, ok := discussionsMap[item.discussionID]
			if !ok {
				continue
			}
			gameDetails, ok := gamesMap[disc.Game]
			if !ok {
				continue
			}
			result = append(result, Activity{
				Type:      item.raw.Activity,
				User:      userDetails,
				CreatedAt: item.raw.CreatedAt,
				Data: map[string]interface{}{
					"discussion": &discussions.DiscussionWithGameDetails{
						GameDiscussion: disc,
						Game:           gameDetails,
						UserScore:      discScoresMap[disc.ID],
						PostsCount:     discPostCountsMap[disc.ID],
					},
				},
			})
		case activity.NewPost:
			discShort, ok := shortDiscussionsMap[item.discussionID]
			if !ok {
				continue
			}
			p, ok := postsMap[item.postID]
			if !ok {
				continue
			}
			result = append(result, Activity{
				Type:      item.raw.Activity,
				User:      userDetails,
				CreatedAt: item.raw.CreatedAt,
				Data: map[string]interface{}{
					"discussion": &discShort,
					"post": &posts.PostWithScore{
						DiscussionPost: p,
						UserScore:      postScoresMap[p.ID],
					},
				},
			})
		}
	}
	return result, nil
}

func GetReviewActivity(userActivity activity.UserActivity, userID uint) (*Activity, error) {
	reviewActivityData := activity.ReviewActivityData{}
	if err := json.Unmarshal(userActivity.ActivityData, &reviewActivityData); err != nil {
		return nil, err
	}
	review, err := reviews.GetReviewWithGameDetailsById(reviewActivityData.ReviewID, userID)
	if err != nil {
		return nil, err
	}
	return &Activity{
		Type: userActivity.Activity,
		Data: map[string]interface{}{
			"review": review,
		},
	}, nil
}

func GetDiscussionActivity(userActivity activity.UserActivity, userID uint) (*Activity, error) {
	discussionActivityData := activity.DiscussionActivityData{}
	if err := json.Unmarshal(userActivity.ActivityData, &discussionActivityData); err != nil {
		return nil, err
	}
	discussion, err := discussions.GetDiscussionWithGameDetails(discussionActivityData.DiscussionID, userID)
	if err != nil {
		return nil, err
	}
	return &Activity{
		Type: userActivity.Activity,
		Data: map[string]interface{}{
			"discussion": discussion,
		},
	}, nil
}

func GetPostActivity(userActivity activity.UserActivity, userID uint) (*Activity, error) {
	postActivityData := activity.PostActivityData{}
	if err := json.Unmarshal(userActivity.ActivityData, &postActivityData); err != nil {
		return nil, err
	}
	discussion, err := discussions.GetDiscussionShortInfo(postActivityData.DiscussionID)
	if err != nil {
		return nil, err
	}
	post, err := posts.GetPostByID(postActivityData.PostID, userID)
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		return nil, err
	}
	return &Activity{
		Type: userActivity.Activity,
		Data: map[string]interface{}{
			"discussion": discussion,
			"post":       post,
		},
	}, nil
}
