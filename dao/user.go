package dao

import "GoogleWireTest/dao/model"

type DaoUserService struct {
}

func NewUserService() *DaoUserService {
	return &DaoUserService{}
}

func (DaoUserService) GetUsers() ([]model.User, error) {
	return []model.User{{1, "李四1", 18}, {2, "李四2", 18}}, nil
}
