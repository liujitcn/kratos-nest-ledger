package kratosnestledger

import (
	"github.com/google/wire"
	"github.com/liujitcn/kratos-admin/backend"
	"github.com/liujitcn/kratos-admin/backend/pkg/projectaccess"
	kratoscore "github.com/liujitcn/kratos-core"
	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/job"
	"github.com/liujitcn/kratos-core/module"
	"github.com/liujitcn/kratos-core/queue"
	"github.com/liujitcn/kratos-core/sse"
	"github.com/liujitcn/kratos-kit/database/gorm"
	projectModule "github.com/liujitcn/kratos-nest-ledger/backend/internal/module"
)

// ProviderSet 提供当前项目独立应用所需的 Core、Admin 和业务模块依赖。
var ProviderSet = wire.NewSet(
	kratoscore.ProviderSet,
	backend.ProviderSet,
	hostProviderSet,
)

// hostProviderSet 将当前项目业务模块与 Admin 的具名贡献合并为 Core 集合。
var hostProviderSet = wire.NewSet(
	projectaccess.NewLifecycle,
	ProvideResources,
	ProvideModules,
	ProvideTasks,
	ProvideStreams,
	ProvideConsumers,
)

// ProvideResources 在业务模块内部创建项目资源，并合并 Admin 的静态资源。
func ProvideResources(adminResources backend.AdminResources) module.Resources {
	projectResources := projectModule.NewModuleResources()
	resources := make(module.Resources, 0, len(adminResources)+len(projectResources))
	resources = append(resources, module.Resources(adminResources)...)
	resources = append(resources, projectResources...)
	return resources
}

// ProvideModules 在业务根包内完成项目模块构造，并合并 Admin 的协议模块。
func ProvideModules(adminModules backend.AdminModules, baseCase *biz.BaseCase, databases map[string]*gorm.Client) (module.Modules, func(), error) {
	projectModules, cleanup, err := projectModule.BuildModules(baseCase, databases)
	if err != nil {
		return nil, nil, err
	}
	modules := make(module.Modules, 0, len(adminModules)+len(projectModules))
	modules = append(modules, module.Modules(adminModules)...)
	modules = append(modules, projectModules...)
	return modules, cleanup, nil
}

// ProvideTasks 装配当前项目的定时任务，并合并 Admin 的任务执行器。
func ProvideTasks(adminTasks backend.AdminTasks, baseCase *biz.BaseCase, databases map[string]*gorm.Client) (job.Tasks, func(), error) {
	projectTasks, cleanup, err := projectModule.BuildTasks(baseCase, databases)
	if err != nil {
		return nil, nil, err
	}
	tasks := make(job.Tasks, 0, len(adminTasks)+len(projectTasks))
	tasks = append(tasks, job.Tasks(adminTasks)...)
	tasks = append(tasks, projectTasks...)
	return tasks, cleanup, nil
}

// ProvideStreams 将 Admin SSE 流转换为 Core 流集合。
func ProvideStreams(adminStreams backend.AdminStreams) sse.Streams {
	return sse.Streams(adminStreams)
}

// ProvideConsumers 将 Admin 队列消费者转换为 Core 消费者集合。
func ProvideConsumers(adminConsumers backend.AdminConsumers) queue.Consumers {
	return queue.Consumers(adminConsumers)
}
