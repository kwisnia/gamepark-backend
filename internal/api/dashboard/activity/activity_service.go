package activity

import (
	"encoding/json"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

func CreateNewActivity(userID uint, activity ActivityType, activityData interface{}) error {
	return CreateNewActivityWithTx(nil, userID, activity, activityData)
}

func CreateNewActivityWithTx(tx *gorm.DB, userID uint, activity ActivityType, activityData interface{}) error {
	activityJSON, err := json.Marshal(activityData)
	if err != nil {
		return err
	}
	newActivity := UserActivity{
		UserID:       userID,
		Activity:     activity,
		ActivityData: datatypes.JSON(activityJSON),
	}
	if tx != nil {
		return tx.Create(&newActivity).Error
	}
	return CreateActivity(&newActivity)
}

func GetActivitiesForUser(userID uint, pageSize int, page int) ([]UserActivity, error) {
	offset := pageSize * (page - 1)
	return GetActivitiesByUser(userID, pageSize, offset)
}

func GetActivitiesForUsers(userIDs []uint, pageSize int, page int) ([]UserActivity, error) {
	if len(userIDs) == 0 {
		return []UserActivity{}, nil
	}
	offset := pageSize * (page - 1)
	return GetActivitiesByUsers(userIDs, pageSize, offset)
}
