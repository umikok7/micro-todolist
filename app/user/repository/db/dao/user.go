package dao

import (
	"context"
	"gorm.io/gorm"
	"micro-todoListV2/app/user/repository/db/model"
)

type UserDao struct {
	*gorm.DB
}

// NewUserDao 通过这种方式让ctx贯穿整个链路
func NewUserDao(ctx context.Context) *UserDao {
	if ctx == nil {
		ctx = context.Background()
	}
	return &UserDao{NewDBClient(ctx)}
}

func (dao *UserDao) FindUserByUserName(userName string) (r *model.User, err error) {
	err = dao.Model(&model.User{}).Where("user_name=?", userName).Find(&r).Error
	if err != nil {
		return
	}
	return
}

func (dao *UserDao) CreateUser(in *model.User) (err error) {
	return dao.Model(&model.User{}).Create(&in).Error
}
