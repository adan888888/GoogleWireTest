//go:build wireinject
// +build wireinject

package main

import (
	"GoogleWireTest/biz"
	"GoogleWireTest/dao"
	"GoogleWireTest/service"
	"github.com/google/wire"
)

// ProviderSet 示例：使用 wire.NewSet 组织相关的 provider 函数

// StuProviderSet 学生相关的完整 provider set
// 依赖链：dao.NewDaoService -> biz.NewBizService -> service.NewApiService
var StuProviderSet = wire.NewSet(
	dao.NewDaoService,     // 学生 DAO，返回 *dao.DaoStudentService
	biz.NewBizService,     // 学生业务逻辑，需要 *dao.DaoStudentService，返回 *biz.BizStu
	service.NewApiService, // 学生 API 服务，需要 *biz.BizStu
)

// UserProviderSet 用户相关的完整 provider set
// 依赖链：dao.NewUserService -> biz.NewUserBiz -> service.NewUserService
var UserProviderSet = wire.NewSet(
	dao.NewUserService,     // 用户 DAO，返回 *dao.DaoUserService
	biz.NewUserBiz,         // 用户业务逻辑，需要 *dao.DaoUserService，返回 *biz.BizUser
	service.NewUserService, // 用户 API 服务，需要 *biz.BizUser
)

// InitializeApiService 初始化 ApiStuService 及其所有依赖
// 方式1：直接使用 provider set
func InitializeApiService() (*service.ApiStuService, error) {
	wire.Build(StuProviderSet)
	return nil, nil
}

// InitializeApiUserService 初始化 ApiUserService 及其所有依赖
// 方式2：组合使用多个 provider set
func InitializeApiUserService() (*service.ApiUserService, error) {
	wire.Build(UserProviderSet)
	return nil, nil
}
