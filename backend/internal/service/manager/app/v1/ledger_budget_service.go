package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerBudgetService 移动端月度预算服务。
type LedgerBudgetService struct {
	appv1.UnimplementedLedgerBudgetServiceServer
	ledgerBudgetCase *bizapp.LedgerBudgetCase
}

// NewLedgerBudgetService 创建移动端月度预算服务。
func NewLedgerBudgetService(ledgerBudgetCase *bizapp.LedgerBudgetCase) *LedgerBudgetService {
	return &LedgerBudgetService{ledgerBudgetCase: ledgerBudgetCase}
}

// GetBudget 查询月度预算。
func (s *LedgerBudgetService) GetBudget(ctx context.Context, req *appv1.GetLedgerBudgetRequest) (*appv1.GetLedgerBudgetResponse, error) {
	result, err := s.ledgerBudgetCase.GetBudget(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetBudget %v", err))
		return nil, errorsx.WrapInternal(err, "查询月度预算失败")
	}
	return result, nil
}

// UpsertBudget 保存月度预算。
func (s *LedgerBudgetService) UpsertBudget(ctx context.Context, req *appv1.UpsertLedgerBudgetRequest) (*appv1.UpsertLedgerBudgetResponse, error) {
	result, err := s.ledgerBudgetCase.UpsertBudget(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("UpsertBudget %v", err))
		return nil, errorsx.WrapInternal(err, "保存月度预算失败")
	}
	return result, nil
}
