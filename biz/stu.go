package biz

import (
	"GoogleWireTest/dao"
	"GoogleWireTest/model"
)

type BizService struct {
	d *dao.DaoService
}

func NewBizService(service *dao.DaoService) *BizService {
	return &BizService{
		d: service,
	}
}
func (b *BizService) GetStu() ([]model.Student, error) {
	return b.d.GetAllStu()
}
