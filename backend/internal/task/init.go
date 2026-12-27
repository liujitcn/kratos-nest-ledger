package task

import (
	"github.com/google/wire"
	"github.com/liujitcn/kratos-core/job"
	biz "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/task/manager/app"
)

// ProviderSet 统一注册当前项目的任务执行器及其业务依赖。
var ProviderSet = wire.NewSet(
	biz.ProviderSet,
	app.NewLedgerFixedOccurrenceTask,
	NewTask,
)

// NewTask 收集当前项目的定时任务执行器。
func NewTask(ledgerFixedOccurrenceTask *app.LedgerFixedOccurrenceTask) job.Tasks {
	return job.Tasks{
		{Name: app.LedgerFixedOccurrenceTaskName, Exec: ledgerFixedOccurrenceTask},
	}
}
