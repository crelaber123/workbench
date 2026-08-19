package dao

import (
	"time"

	"workbench/server/internal/database"
	"workbench/server/model"
)

func GetUserByUsername(username string) (*model.User, error) {
	var u model.User
	err := database.DB().Unscoped().Model(&model.User{}).
		Where("username = ? AND deleted_at = 0", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUserByID(id int64) (*model.User, error) {
	var u model.User
	err := database.DB().Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at = 0", id).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func ListUsers() ([]model.User, error) {
	var rows []model.User
	err := database.DB().Unscoped().Model(&model.User{}).
		Where("deleted_at = 0").Order("id ASC").Find(&rows).Error
	return rows, err
}

func CreateUser(u *model.User) error {
	return database.DB().Create(u).Error
}

func UpdateUserPassword(id int64, hash string) error {
	return database.DB().Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("password_hash", hash).Error
}

func UpdateUserStatus(id int64, status int8) error {
	return database.DB().Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("status", status).Error
}

func SoftDeleteUser(id int64) error {
	return database.DB().Unscoped().Model(&model.User{}).
		Where("id = ? AND deleted_at = 0", id).
		Update("deleted_at", time.Now().Unix()).Error
}

func CountAdmins() (int64, error) {
	var n int64
	err := database.DB().Unscoped().Model(&model.User{}).
		Where("deleted_at = 0 AND role = ? AND status = ?", model.RoleAdmin, model.UserStatusEnabled).
		Count(&n).Error
	return n, err
}
