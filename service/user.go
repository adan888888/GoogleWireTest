package service

import (
	"GoogleWireTest/biz"
	"GoogleWireTest/dao/model"
)

type ApiUserService struct {
	b *biz.BizUser
}

func NewUserService(b *biz.BizUser) *ApiUserService {
	return &ApiUserService{b: b}
}
func (u *ApiUserService) GetA() ([]model.User, error) {
	return u.b.GetU()
}
