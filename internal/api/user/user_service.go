package user

import (
	"fmt"
	"net/http"

	"github.com/kwisnia/inzynierka-backend/internal/api/achievements"
	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/uploader"
)

type BasicUserDetails struct {
	Username       string  `json:"username"`
	DisplayName    string  `json:"displayName"`
	ID             uint    `json:"id"`
	Avatar         *string `json:"avatar"`
	FollowerCount  uint    `json:"followerCount"`
	FollowingCount uint    `json:"followingCount"`
	Bio            string  `json:"bio"`
	Banner         *string `json:"banner"`
	BannerPosition float32 `json:"bannerPosition"`
	UserScore      int     `json:"userScore"`
	IsFollowed     *bool   `json:"isFollowed,omitempty"`
}

func toBasicUserDetails(u userschema.User) BasicUserDetails {
	return BasicUserDetails{
		Username:       u.Username,
		DisplayName:    u.UserProfile.DisplayName,
		ID:             u.ID,
		Avatar:         u.UserProfile.Avatar,
		FollowerCount:  u.FollowerCount,
		FollowingCount: u.FollowingCount,
		Bio:            u.UserProfile.Bio,
		Banner:         u.UserProfile.Banner,
		BannerPosition: u.UserProfile.BannerPosition,
		UserScore:      u.UserProfile.UserScore,
	}
}

func GetUserDetails(userName string) *DetailsResponse {
	user := GetByUsername(userName)
	if user == nil {
		return nil
	}
	return &DetailsResponse{
		Username:       user.Username,
		DisplayName:    user.UserProfile.DisplayName,
		ID:             user.ID,
		Lists:          user.Lists,
		Avatar:         user.UserProfile.Avatar,
		FollowerCount:  user.FollowerCount,
		FollowingCount: user.FollowingCount,
		Bio:            user.UserProfile.Bio,
		Banner:         user.UserProfile.Banner,
		BannerPosition: user.UserProfile.BannerPosition,
		UserScore:      user.UserProfile.UserScore,
		UserUnlocks:    user.UserFeatureUnlock,
	}
}

func GetBasicUserDetailsByUsername(username string, viewerID uint) *BasicUserDetails {
	u := GetProfileUserByUsername(username)
	if u == nil {
		return nil
	}
	details := toBasicUserDetails(*u)
	if viewerID > 0 {
		slice := []BasicUserDetails{details}
		if err := PopulateIsFollowed(viewerID, slice); err == nil {
			details = slice[0]
		}
	}
	return &details
}

func GetBasicUserDetailsByID(userID uint) *BasicUserDetails {
	u := GetProfileUserByID(userID)
	if u == nil {
		return nil
	}
	details := toBasicUserDetails(*u)
	return &details
}

func GetBasicUserDetailsByIDs(userIDs []uint) (map[uint]BasicUserDetails, error) {
	result := make(map[uint]BasicUserDetails, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	usersMap, err := GetProfileUsersByIDs(userIDs)
	if err != nil {
		return nil, err
	}
	for id, u := range usersMap {
		result[id] = toBasicUserDetails(u)
	}
	return result, nil
}

// PopulateIsFollowed sets IsFollowed in a single batch query when viewerID > 0.
func PopulateIsFollowed(viewerID uint, users []BasicUserDetails) error {
	if viewerID == 0 || len(users) == 0 {
		return nil
	}
	targetIDs := make([]uint, 0, len(users))
	for _, u := range users {
		if u.ID != 0 {
			targetIDs = append(targetIDs, u.ID)
		}
	}
	if len(targetIDs) == 0 {
		return nil
	}
	var followedRows []uint
	if err := database.DB.Model(&userschema.Following{}).
		Select("followed").
		Where("user_id = ? AND followed IN ?", viewerID, targetIDs).
		Find(&followedRows).Error; err != nil {
		return err
	}
	followedSet := make(map[uint]bool, len(followedRows))
	for _, id := range followedRows {
		followedSet[id] = true
	}
	for i := range users {
		val := followedSet[users[i].ID]
		users[i].IsFollowed = &val
	}
	return nil
}

func GetUsers(pageSize int, page int, search string, viewerID uint) ([]BasicUserDetails, error) {
	offset := pageSize * (page - 1)
	users, err := GetBySearch(pageSize, offset, search)
	if err != nil {
		return nil, err
	}
	usersDetails := make([]BasicUserDetails, len(users))
	for i, u := range users {
		usersDetails[i] = toBasicUserDetails(u)
	}
	if err := PopulateIsFollowed(viewerID, usersDetails); err != nil {
		return nil, err
	}
	return usersDetails, nil
}

func UpdateUserProfile(userID uint, username string, userProfileForm ProfileEditForm) error {
	user := GetByID(userID)
	if user == nil {
		return fmt.Errorf("user not found")
	}
	userUnlocks := user.UserFeatureUnlock
	if user.Username != username {
		return fmt.Errorf("invalid permissions")
	}
	user.UserProfile.DisplayName = userProfileForm.DisplayName
	user.UserProfile.Bio = userProfileForm.Bio
	if userProfileForm.Avatar != nil {
		validFile := true
		if !userUnlocks.AnimatedAvatar {
			fileContent, err := userProfileForm.Avatar.Open()
			if err != nil {
				return err
			}
			buf := make([]byte, 512)
			_, readErr := fileContent.Read(buf)
			fileContent.Close()
			if readErr != nil {
				return readErr
			}
			if http.DetectContentType(buf) == "image/gif" {
				validFile = false
			}
		}
		if validFile {
			avatarFilePath, err := uploader.UploadFile(*userProfileForm.Avatar)
			if err != nil {
				return err
			}
			user.UserProfile.Avatar = &avatarFilePath
		} else {
			return fmt.Errorf("invalid file type")
		}
	}
	if userProfileForm.Banner != nil {
		validFile := true
		if !userUnlocks.AnimatedBanner {
			fileContent, err := userProfileForm.Banner.Open()
			if err != nil {
				return err
			}
			buf := make([]byte, 512)
			_, readErr := fileContent.Read(buf)
			fileContent.Close()
			if readErr != nil {
				return readErr
			}
			if http.DetectContentType(buf) == "image/gif" {
				validFile = false
			}
		}
		if validFile {
			bannerFilePath, err := uploader.UploadFile(*userProfileForm.Banner)
			if err != nil {
				return err
			}
			user.UserProfile.Banner = &bannerFilePath
		} else {
			return fmt.Errorf("invalid file type")
		}
	}
	if userProfileForm.RemoveBanner {
		user.UserProfile.Banner = nil
	}
	return UpdateUser(user)
}

func UpdateUserBannerPosition(userID uint, bannerPosition float32) error {
	res := database.DB.Model(&userschema.UserProfile{}).
		Where("user_id = ?", userID).
		Update("banner_position", bannerPosition)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func GetUserAchievements(username string) ([]achievements.Achievement, error) {
	userID, err := GetIDByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return achievements.GetAchievementsForUser(userID)
}
