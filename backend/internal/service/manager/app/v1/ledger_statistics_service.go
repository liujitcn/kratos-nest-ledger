package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerStatisticsService 移动端账单统计服务。
type LedgerStatisticsService struct {
	appv1.UnimplementedLedgerStatisticsServiceServer
	ledgerStatisticsCase *bizapp.LedgerStatisticsCase
}

// NewLedgerStatisticsService 创建移动端账单统计服务。
func NewLedgerStatisticsService(ledgerStatisticsCase *bizapp.LedgerStatisticsCase) *LedgerStatisticsService {
	return &LedgerStatisticsService{ledgerStatisticsCase: ledgerStatisticsCase}
}

// GetStatistics 查询账单统计。
func (s *LedgerStatisticsService) GetStatistics(ctx context.Context, req *appv1.GetLedgerStatisticsRequest) (*appv1.GetLedgerStatisticsResponse, error) {
	result, err := s.ledgerStatisticsCase.GetStatistics(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetStatistics %v", err))
		return nil, errorsx.WrapInternal(err, "查询账单统计失败")
	}
	return result, nil
}
