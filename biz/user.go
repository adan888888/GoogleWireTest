package biz

import (
	"GoogleWireTest/dao"
	"GoogleWireTest/dao/model"
)

type BizUser struct {
	d *dao.DaoUserService
}

func NewUserBiz(d *dao.DaoUserService) *BizUser {
	return &BizUser{d: d}
}
func (b *BizUser) GetU() ([]model.User, error) {
	return b.d.GetUsers()
}
