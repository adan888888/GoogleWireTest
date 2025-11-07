//go:build wireinject
// +build wireinject

package main

import (
	"GoogleWireTest/biz"
	"GoogleWireTest/dao"
	"GoogleWireTest/service"
	"github.com/google/wire"
)

// InitializeApiService 初始化 ApiService 及其所有依赖
func InitializeApiService() (*service.ApiService, error) {
	wire.Build(
		biz.NewBizService,
		dao.NewDaoService,
		service.NewApiService,
	)
	return nil, nil
}
