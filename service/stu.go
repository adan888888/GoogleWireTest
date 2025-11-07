package service

import (
	"GoogleWireTest/biz"
	"GoogleWireTest/model"
)

type ApiService struct {
	b *biz.BizService
}

func NewApiService(biz *biz.BizService) *ApiService {
	return &ApiService{
		b: biz,
	}
}
func (a *ApiService) GetStuList() ([]model.Student, error) {
	return a.b.GetStu()
}
