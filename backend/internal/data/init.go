package data

import (
	"github.com/google/wire"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
)

// ProviderSet 提供当前项目的数据访问依赖。
var ProviderSet = wire.NewSet(
	data.ProviderSet,
	wire.Bind(new(data.QueryProvider), new(*data.Data)),
)

// Models 汇总当前项目的数据库模型。
func Models() []any {
	return data.Models()
}
