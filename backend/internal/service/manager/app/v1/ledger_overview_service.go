package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerOverviewService 移动端账单首页聚合服务。
type LedgerOverviewService struct {
	appv1.UnimplementedLedgerOverviewServiceServer
	ledgerOverviewCase *bizapp.LedgerOverviewCase
}

// NewLedgerOverviewService 创建移动端账单首页聚合服务。
func NewLedgerOverviewService(ledgerOverviewCase *bizapp.LedgerOverviewCase) *LedgerOverviewService {
	return &LedgerOverviewService{ledgerOverviewCase: ledgerOverviewCase}
}

// GetOverview 查询账单首页月度概览。
func (s *LedgerOverviewService) GetOverview(ctx context.Context, req *appv1.GetLedgerOverviewRequest) (*appv1.GetLedgerOverviewResponse, error) {
	result, err := s.ledgerOverviewCase.GetOverview(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetOverview %v", err))
		return nil, errorsx.WrapInternal(err, "查询账单首页失败")
	}
	return result, nil
}
