package model

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User 定义的是user model，就是数据库模型
type User struct {
	gorm.Model
	UserName       string `gorm:"unique"`
	PasswordDigest string
}

var PasswordCast = 12

func (user *User) SetPassword(password string) (err error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), PasswordCast)
	if err != nil {
		return
	}
	user.PasswordDigest = string(bytes)
	return
}

func (user *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordDigest), []byte(password))
	return err == nil
}
