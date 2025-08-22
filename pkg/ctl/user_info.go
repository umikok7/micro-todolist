package ctl

import (
	"context"
	"errors"
)

type key int

var userKey key // 通过key这种类型来声明一个私有类型的变量 userKey，用于作为 context 中存储用户信息的唯一、私有的键 (Key)。

type UserInfo struct {
	Id uint `json:"id"`
}

// NewContext 将用户信息存入context当中
func NewContext(ctx context.Context, u *UserInfo) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func FromContext(ctx context.Context) (*UserInfo, bool) {
	u, ok := ctx.Value(userKey).(*UserInfo)
	return u, ok
}

func GetUserInfo(ctx context.Context) (*UserInfo, error) {
	user, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("获取用户信息失败")
	}
	return user, nil
}
