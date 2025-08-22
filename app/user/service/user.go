package service

import (
	"context"
	"errors"
	"micro-todoListV2/app/user/repository/db/dao"
	"micro-todoListV2/app/user/repository/db/model"
	"micro-todoListV2/idl/pb"
	"micro-todoListV2/pkg/e"
	"sync"
)

type UserSrv struct {
}

var UserSevIns *UserSrv
var UserSevOnce sync.Once

// GetUserSrv 懒汉式的单例模式 lazy-loading  与之对应的是 饿汉式
func GetUserSrv() *UserSrv {
	UserSevOnce.Do(func() {
		UserSevIns = &UserSrv{}
	})
	return UserSevIns
}

//// GetUserSrvHungry 饿汉式如下
//func GetUserSrvHungry() *UserSrv {
//	if UserSevIns == nil {
//		return new(UserSrv)
//	}
//	return UserSevIns
//}

func (u *UserSrv) UserLogin(ctx context.Context, req *pb.UserRequest, resp *pb.UserDetailResponse) (err error) {
	resp.Code = e.Success
	// 查看是否有这个人
	user, err := dao.NewUserDao(ctx).FindUserByUserName(req.UserName)
	if err != nil {
		resp.Code = e.Error
		return err
	}
	if user.ID == 0 {
		err = errors.New("用户不存在")
		resp.Code = e.Error
		return err
	}
	if !user.CheckPassword(req.Password) {
		err = errors.New("用户密码错误")
		resp.Code = e.Error
		return err
	}
	resp.UserDetail = BuildUser(user)
	return
}

func BuildUser(item *model.User) *pb.UserModel {
	return &pb.UserModel{
		ID:        uint32(item.ID),
		UserName:  item.UserName,
		CreatedAt: item.CreatedAt.Unix(),
		UpdatedAt: item.UpdatedAt.Unix(),
	}
}

func (u *UserSrv) UserRegister(ctx context.Context, req *pb.UserRequest, resp *pb.UserDetailResponse) (err error) {
	resp.Code = e.Success
	if req.Password != req.PasswordConfirm {
		err = errors.New("两次密码不一致")
		resp.Code = e.Error
		return
	}
	if req.Password == "" {
		err = errors.New("密码不能为空")
		resp.Code = e.Error
		return
	}
	user, err := dao.NewUserDao(ctx).FindUserByUserName(req.UserName)
	if err != nil {
		resp.Code = e.Error
		return
	}
	if user.ID > 0 {
		err = errors.New("用户名已存在")
		resp.Code = e.Error
		return
	}
	user = &model.User{
		UserName: req.UserName,
	}
	// 加密密码
	if err = user.SetPassword(req.Password); err != nil {
		resp.Code = e.Error
		return
	}
	if err = dao.NewUserDao(ctx).CreateUser(user); err != nil {
		resp.Code = e.Error
		return
	}
	return
}
