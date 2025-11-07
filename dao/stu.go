package dao

import "GoogleWireTest/model"

type DaoService struct {
}

func NewDaoService() *DaoService {
	return &DaoService{}
}

func (DaoService) GetAllStu() ([]model.Student, error) {
	return []model.Student{{ID: uint(1), Name: "zs1", Age: 18}, {ID: uint(2), Name: "zs2", Age: 19}}, nil
}
