package service

import (
	"GoogleWireTest/biz"
	"GoogleWireTest/dao/model"
)

type ApiStuService struct {
	b *biz.BizStu
}

func NewApiService(biz *biz.BizStu) *ApiStuService {
	return &ApiStuService{
		b: biz,
	}
}
func (a *ApiStuService) GetStuList() ([]model.Student, error) {
	return a.b.GetStu()
}
