package followers

import (
	"errors"
	"fmt"

	"github.com/kwisnia/inzynierka-backend/internal/api/user"
	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
	"gorm.io/gorm"
)

func FollowUser(userID uint, followUsername string) error {
	targetID, err := user.GetIDByUsername(followUsername)
	if err != nil {
		return fmt.Errorf("user not found")
	}
	if userID == targetID {
		return fmt.Errorf("cannot follow yourself")
	}
	return CreateFollowing(&userschema.Following{
		UserID:   userID,
		Followed: targetID,
	})
}

func UnfollowUser(userID uint, followUsername string) error {
	targetID, err := user.GetIDByUsername(followUsername)
	if err != nil {
		return fmt.Errorf("user not found")
	}
	return DeleteFollowing(&userschema.Following{
		UserID:   userID,
		Followed: targetID,
	})
}

func GetUserFollowers(username string, pageSize int, page int, viewerID uint) ([]user.BasicUserDetails, error) {
	targetID, err := user.GetIDByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	offset := pageSize * (page - 1)
	followers, err := GetFollowersByUser(targetID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	if len(followers) == 0 {
		return []user.BasicUserDetails{}, nil
	}
	followerIDs := make([]uint, len(followers))
	for i, f := range followers {
		followerIDs[i] = f.UserID
	}
	usersMap, err := user.GetBasicUserDetailsByIDs(followerIDs)
	if err != nil {
		return nil, err
	}
	users := make([]user.BasicUserDetails, 0, len(followers))
	for _, f := range followers {
		if details, ok := usersMap[f.UserID]; ok {
			users = append(users, details)
		}
	}
	if err := user.PopulateIsFollowed(viewerID, users); err != nil {
		return nil, err
	}
	return users, nil
}

func GetUserFollowing(username string, pageSize int, page int, viewerID uint) ([]user.BasicUserDetails, error) {
	targetID, err := user.GetIDByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	offset := pageSize * (page - 1)
	following, err := GetFollowingByUser(targetID, pageSize, offset)
	if err != nil {
		return nil, err
	}
	if len(following) == 0 {
		return []user.BasicUserDetails{}, nil
	}
	followedIDs := make([]uint, len(following))
	for i, f := range following {
		followedIDs[i] = f.Followed
	}
	usersMap, err := user.GetBasicUserDetailsByIDs(followedIDs)
	if err != nil {
		return nil, err
	}
	users := make([]user.BasicUserDetails, 0, len(following))
	for _, f := range following {
		if details, ok := usersMap[f.Followed]; ok {
			users = append(users, details)
		}
	}
	if err := user.PopulateIsFollowed(viewerID, users); err != nil {
		return nil, err
	}
	return users, nil
}

func CheckFollowConnection(userID uint, followUsername string) bool {
	targetID, err := user.GetIDByUsername(followUsername)
	if err != nil {
		return false
	}
	followCheck, err := GetFollowConnection(userID, targetID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false
	}
	return followCheck != nil
}

func GetAllFollowingsForUser(userID uint) ([]userschema.Following, error) {
	return GetAllFollowingsByUser(userID)
}
