package user

import (
	"strings"

	"github.com/kwisnia/inzynierka-backend/internal/api/user/userschema"
	"github.com/kwisnia/inzynierka-backend/internal/pkg/config/database"
	"gorm.io/gorm"
)

func SaveNewUser(u *userschema.User) error {
	return database.DB.Create(u).Error
}

func UpdateUser(u *userschema.User) error {
	return database.DB.Session(&gorm.Session{FullSaveAssociations: true}).Save(u).Error
}

func GetIDByUsername(username string) (uint, error) {
	var row struct {
		ID uint
	}
	if err := database.DB.Model(&userschema.User{}).Select("id").Where("LOWER(username) = ?", strings.ToLower(username)).Take(&row).Error; err != nil {
		return 0, err
	}
	return row.ID, nil
}

func GetAuthByUsername(username string) *userschema.User {
	var u userschema.User
	if err := database.DB.Where("LOWER(username) = ?", strings.ToLower(username)).First(&u).Error; err != nil {
		return nil
	}
	return &u
}

func ExistsByID(id uint) bool {
	var count int64
	if err := database.DB.Model(&userschema.User{}).Where("id = ?", id).Limit(1).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func GetByUsername(username string) *userschema.User {
	var u userschema.User
	if err := database.DB.Preload("UserProfile").Preload("UserFeatureUnlock").Preload("Lists").Where("LOWER(username) = ?", strings.ToLower(username)).First(&u).Error; err != nil {
		return nil
	}
	return &u
}

func GetByID(id uint) *userschema.User {
	var u userschema.User
	if err := database.DB.Preload("UserProfile").Preload("UserFeatureUnlock").Preload("Lists").Where("id = ?", id).First(&u).Error; err != nil {
		return nil
	}
	return &u
}

func GetProfileUserByUsername(username string) *userschema.User {
	var u userschema.User
	if err := database.DB.Preload("UserProfile").Where("LOWER(username) = ?", strings.ToLower(username)).First(&u).Error; err != nil {
		return nil
	}
	return &u
}

func GetProfileUserByID(id uint) *userschema.User {
	var u userschema.User
	if err := database.DB.Preload("UserProfile").Where("id = ?", id).First(&u).Error; err != nil {
		return nil
	}
	return &u
}

func GetProfileUsersByIDs(ids []uint) (map[uint]userschema.User, error) {
	result := make(map[uint]userschema.User, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var users []userschema.User
	if err := database.DB.Preload("UserProfile").Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}
	for _, u := range users {
		result[u.ID] = u
	}
	return result, nil
}

func GetBySearch(pageSize int, offset int, search string) ([]userschema.User, error) {
	var users []userschema.User
	query := GetPageQuery(pageSize, offset, search)
	if err := query.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func GetPageQuery(pageSize int, offset int, search string) *gorm.DB {
	query := database.DB.Preload("UserProfile").Model(&userschema.User{}).
		Limit(pageSize).Offset(offset).Order("created_at DESC")
	if trimmed := strings.TrimSpace(search); trimmed != "" {
		query = query.Where("LOWER(username) LIKE ?", "%"+strings.ToLower(trimmed)+"%")
	}
	return query
}
