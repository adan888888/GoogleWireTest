package biz

import (
	"GoogleWireTest/dao"
	"GoogleWireTest/dao/model"
)

type BizStu struct {
	d *dao.DaoStudentService
}

func NewBizService(service *dao.DaoStudentService) *BizStu {
	return &BizStu{
		d: service,
	}
}
func (b *BizStu) GetStu() ([]model.Student, error) {
	return b.d.GetAllStu()
}
