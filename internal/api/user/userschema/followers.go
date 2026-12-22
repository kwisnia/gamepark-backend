package userschema

import (
	"gorm.io/gorm"
)

type Following struct {
	UserID   uint `gorm:"primaryKey"`
	Followed uint `gorm:"primaryKey;index"`
}

// after create hook
func (f *Following) AfterCreate(tx *gorm.DB) error {
	if tx.RowsAffected == 0 {
		return nil
	}
	err := tx.Model(&User{}).Where("id = ?", f.UserID).Updates(
		map[string]interface{}{
			"following_count": gorm.Expr("following_count + ?", 1),
		}).Error
	if err != nil {
		return err
	}
	err = tx.Model(&User{}).Where("id = ?", f.Followed).Updates(
		map[string]interface{}{
			"follower_count": gorm.Expr("follower_count + ?", 1),
		}).Error
	return err
}

// after delete hook
func (f *Following) AfterDelete(tx *gorm.DB) (err error) {
	if tx.RowsAffected == 0 {
		return nil
	}
	err = tx.Model(&User{}).Where("id = ?", f.UserID).Updates(
		map[string]interface{}{
			"following_count": gorm.Expr("following_count - ?", 1),
		}).Error
	if err != nil {
		return err
	}
	err = tx.Model(&User{}).Where("id = ?", f.Followed).Updates(
		map[string]interface{}{
			"follower_count": gorm.Expr("follower_count - ?", 1),
		}).Error
	return err
}
