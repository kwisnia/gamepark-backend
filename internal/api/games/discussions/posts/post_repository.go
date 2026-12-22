package posts

import (
	"github.com/kwisnia/inzynierka-backend/internal/api/schema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func SaveNewPost(r *schema.DiscussionPost) error {
	return database.DB.Create(r).Error
}

func Update(r *schema.DiscussionPost) error {
	return database.DB.Save(r).Error
}

func GetPageQuery(pageSize int, offset int) *gorm.DB {
	query := database.DB.Model(&schema.DiscussionPost{}).
		Limit(pageSize).Offset(offset).Order("created_at ASC")
	return query
}

func GetByID(id uint) (*schema.DiscussionPost, error) {
	var r schema.DiscussionPost
	if err := database.DB.Where("id = ?", id).First(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

func GetByIDs(ids []uint) (map[uint]schema.DiscussionPost, error) {
	result := make(map[uint]schema.DiscussionPost, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var list []schema.DiscussionPost
	if err := database.DB.Where("id IN ?", ids).Find(&list).Error; err != nil {
		return nil, err
	}
	for _, p := range list {
		result[p.ID] = p
	}
	return result, nil
}

func GetWithoutRepliesByDiscussionID(discussionID uint, pageSize int, offset int) ([]schema.DiscussionPost, error) {
	var posts []schema.DiscussionPost
	query := GetPageQuery(pageSize, offset)
	if err := query.Where("discussion_id = ?", discussionID).Where("original_post_id is null").Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func GetReplyCountForPost(postID uint) (int64, error) {
	var count int64
	if err := database.DB.Model(&schema.DiscussionPost{}).Where("original_post_id = ?", postID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func GetReplyCountsForPosts(postIDs []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(postIDs))
	if len(postIDs) == 0 {
		return result, nil
	}
	type countRow struct {
		OriginalPostID uint
		Count          int64
	}
	var rows []countRow
	if err := database.DB.Model(&schema.DiscussionPost{}).
		Select("original_post_id, COUNT(*) as count").
		Where("original_post_id IN ?", postIDs).
		Group("original_post_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.OriginalPostID] = r.Count
	}
	return result, nil
}

func GetRepliesForPost(postID uint, pageSize int, offset int) ([]schema.DiscussionPost, error) {
	var posts []schema.DiscussionPost
	query := GetPageQuery(pageSize, offset)
	if err := query.Where("original_post_id = ?", postID).Find(&posts).Error; err != nil {
		return nil, err
	}
	return posts, nil
}

func GetPostsCountForDiscussion(discussionID uint) (int64, error) {
	var count int64
	if err := database.DB.Model(&schema.DiscussionPost{}).Where("discussion_id = ?", discussionID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func GetPostsCountsForDiscussions(discIDs []uint) (map[uint]int64, error) {
	result := make(map[uint]int64, len(discIDs))
	if len(discIDs) == 0 {
		return result, nil
	}
	type countRow struct {
		DiscussionID uint
		Count        int64
	}
	var rows []countRow
	if err := database.DB.Model(&schema.DiscussionPost{}).
		Select("discussion_id, COUNT(*) as count").
		Where("discussion_id IN ?", discIDs).
		Group("discussion_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		result[r.DiscussionID] = r.Count
	}
	return result, nil
}

func GetByUserID(userID uint, pageSize int, offset int) ([]schema.DiscussionPost, error) {
	var r []schema.DiscussionPost
	query := GetPageQuery(pageSize, offset)
	if err := query.Where("creator_id = ?", userID).Find(&r).Error; err != nil {
		return nil, err
	}
	return r, nil
}

func CreatePostScore(s *schema.PostScore) error {
	return database.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(s).Error
}

func DeleteScore(s *schema.PostScore) error {
	return database.DB.Where("user_id = ? AND post_id = ?", s.UserID, s.PostID).Delete(s).Error
}

func GetScoreByUserAndPost(userID uint, postID uint) (*schema.PostScore, error) {
	var postScore schema.PostScore
	if err := database.DB.Where("user_id = ? AND post_id = ?", userID, postID).First(&postScore).Error; err != nil {
		return nil, err
	}
	return &postScore, nil
}

func GetScoresByUserAndPosts(userID uint, postIDs []uint) (map[uint]int, error) {
	result := make(map[uint]int, len(postIDs))
	if userID == 0 || len(postIDs) == 0 {
		return result, nil
	}
	var scores []schema.PostScore
	if err := database.DB.Where("user_id = ? AND post_id IN ?", userID, postIDs).Find(&scores).Error; err != nil {
		return nil, err
	}
	for _, s := range scores {
		result[s.PostID] = s.Score
	}
	return result, nil
}

func Delete(r *schema.DiscussionPost) error {
	return database.DB.Delete(r).Error
}

func CountByUser(userID uint) (int64, error) {
	var count int64
	if err := database.DB.Model(&schema.DiscussionPost{}).Where("creator_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}
