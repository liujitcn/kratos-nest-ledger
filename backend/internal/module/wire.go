//go:build wireinject
// +build wireinject

package module

import (
	"github.com/google/wire"
	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/job"
	"github.com/liujitcn/kratos-kit/database/gorm"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/task"
)

// BuildModules 通过内部 Wire 装配当前项目的协议模块。
func BuildModules(baseCase *biz.BaseCase, databases map[string]*gorm.Client) (ProjectModules, func(), error) {
	panic(wire.Build(ProviderSet))
}

// BuildTasks 通过最小依赖集合装配当前项目的定时任务。
func BuildTasks(baseCase *biz.BaseCase, databases map[string]*gorm.Client) (job.Tasks, func(), error) {
	panic(wire.Build(data.ProviderSet, task.ProviderSet))
}
