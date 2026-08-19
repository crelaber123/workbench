package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"workbench/server/dao"
	"workbench/server/internal/database"
	"workbench/server/model"
	"workbench/server/util/authutil"
	apierr "workbench/server/util/errors"
)

type LoginResult struct {
	Token string     `json:"token"`
	User  model.User `json:"user"`
}

func Login(username, password string) (*LoginResult, int, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, apierr.CodeBadRequest, errors.New("username/password required")
	}
	if !database.Ready() {
		return nil, apierr.CodeSettingsDBFailed, errors.New("数据库未就绪，请先启动 MySQL")
	}
	u, err := dao.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeAuthFailed, errors.New("用户名或密码错误")
		}
		return nil, apierr.CodeAuthFailed, err
	}
	if u.Status != model.UserStatusEnabled {
		return nil, apierr.CodeAuthDisabled, errors.New("账号已禁用")
	}
	if !authutil.CheckPassword(u.PasswordHash, password) {
		return nil, apierr.CodeAuthFailed, errors.New("用户名或密码错误")
	}
	token, err := authutil.IssueToken(u.ID, u.Username, u.Role, 0)
	if err != nil {
		return nil, apierr.CodeInternal, err
	}
	return &LoginResult{Token: token, User: *u}, 0, nil
}

func GetMe(userID int64) (*model.User, int, error) {
	u, err := dao.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apierr.CodeUnauthorized, err
		}
		return nil, apierr.CodeInternal, err
	}
	return u, 0, nil
}

func ListUsers() ([]model.User, int, error) {
	rows, err := dao.ListUsers()
	if err != nil {
		return nil, apierr.CodeUserListFailed, err
	}
	if rows == nil {
		rows = []model.User{}
	}
	return rows, 0, nil
}

func CreateUser(username, password, role string) (*model.User, int, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return nil, apierr.CodeBadRequest, errors.New("username/password required")
	}
	if utf8.RuneCountInString(username) < 2 || utf8.RuneCountInString(username) > 32 {
		return nil, apierr.CodeBadRequest, errors.New("用户名长度 2-32")
	}
	if utf8.RuneCountInString(password) < 6 {
		return nil, apierr.CodeBadRequest, errors.New("密码至少 6 位")
	}
	if role != model.RoleAdmin && role != model.RoleUser {
		role = model.RoleUser
	}
	if _, err := dao.GetUserByUsername(username); err == nil {
		return nil, apierr.CodeUserExists, errors.New("用户名已存在")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierr.CodeUserCreateFailed, err
	}
	hash, err := authutil.HashPassword(password)
	if err != nil {
		return nil, apierr.CodeUserCreateFailed, err
	}
	u := &model.User{
		Username:     username,
		PasswordHash: hash,
		Role:         role,
		Status:       model.UserStatusEnabled,
	}
	if err := dao.CreateUser(u); err != nil {
		return nil, apierr.CodeUserCreateFailed, err
	}
	out, err := dao.GetUserByID(u.ID)
	if err != nil {
		return nil, apierr.CodeUserCreateFailed, err
	}
	return out, 0, nil
}

func SetUserStatus(actorID, targetID int64, status int8) (int, error) {
	if targetID == actorID {
		return apierr.CodeBadRequest, errors.New("不能修改自己的状态")
	}
	u, err := dao.GetUserByID(targetID)
	if err != nil {
		return apierr.CodeUserNotFound, err
	}
	if u.Role == model.RoleAdmin && status == model.UserStatusDisabled {
		n, err := dao.CountAdmins()
		if err != nil {
			return apierr.CodeUserUpdateFailed, err
		}
		if n <= 1 {
			return apierr.CodeBadRequest, errors.New("不能禁用唯一管理员")
		}
	}
	if err := dao.UpdateUserStatus(targetID, status); err != nil {
		return apierr.CodeUserUpdateFailed, err
	}
	return 0, nil
}

func ResetUserPassword(targetID int64, password string) (int, error) {
	password = strings.TrimSpace(password)
	if utf8.RuneCountInString(password) < 6 {
		return apierr.CodeBadRequest, errors.New("密码至少 6 位")
	}
	if _, err := dao.GetUserByID(targetID); err != nil {
		return apierr.CodeUserNotFound, err
	}
	hash, err := authutil.HashPassword(password)
	if err != nil {
		return apierr.CodeUserUpdateFailed, err
	}
	if err := dao.UpdateUserPassword(targetID, hash); err != nil {
		return apierr.CodeUserUpdateFailed, err
	}
	return 0, nil
}

func ChangeMyPassword(userID int64, oldPassword, newPassword string) (int, error) {
	u, err := dao.GetUserByID(userID)
	if err != nil {
		return apierr.CodeUnauthorized, err
	}
	if !authutil.CheckPassword(u.PasswordHash, oldPassword) {
		return apierr.CodeAuthFailed, errors.New("原密码错误")
	}
	newPassword = strings.TrimSpace(newPassword)
	if utf8.RuneCountInString(newPassword) < 6 {
		return apierr.CodeBadRequest, errors.New("新密码至少 6 位")
	}
	hash, err := authutil.HashPassword(newPassword)
	if err != nil {
		return apierr.CodeUserUpdateFailed, err
	}
	if err := dao.UpdateUserPassword(userID, hash); err != nil {
		return apierr.CodeUserUpdateFailed, err
	}
	return 0, nil
}
