package dao

import (
	"GoogleWireTest/dao/model"
)

type DaoStudentService struct {
}

func NewDaoService() *DaoStudentService {
	return &DaoStudentService{}
}

func (DaoStudentService) GetAllStu() ([]model.Student, error) {
	return []model.Student{{ID: uint(1), Name: "zs1", Age: 18}, {ID: uint(2), Name: "zs2", Age: 19}}, nil
}
