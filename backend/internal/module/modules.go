// Package module 汇总并注册各业务模块的路由。
//
// 目录约定（见 docs/design/02.整体架构设计.md 3.1/4.2）：
//
//	internal/module/<模块>/
//	├── handler/      HTTP 处理器
//	├── service/      用例编排、事务
//	├── repository/   GORM 数据访问
//	└── model/        实体、DTO、VO
//
// 规划模块：auth、subject、course、learningroute、question、practice、
// interviewbank、interview、student、adminuser、dashboard、setting、oplog。
package module

import (
	"yunshu/backend/internal/module/adminuser"
	"yunshu/backend/internal/module/auth"
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/module/oplog"
	"yunshu/backend/internal/module/setting"
	"yunshu/backend/internal/module/subject"
)

// RegisterAll 注册全部业务模块路由。
func RegisterAll(d contract.Deps, g contract.Groups) {
	// 操作日志服务先行构造，作为审计写入与其他模块的日志读取依赖。
	oplogService := oplog.NewService(d)

	auth.Register(d, g, oplogService)
	oplog.Register(d, g, oplogService)
	adminuser.Register(d, g, oplogService, oplogService)
	setting.Register(d, g, oplogService)
	subject.Register(d, g, oplogService)

	// TODO: 随各模块落地逐个接入：
	//   course.Register(d, g)
	//   ...
}
