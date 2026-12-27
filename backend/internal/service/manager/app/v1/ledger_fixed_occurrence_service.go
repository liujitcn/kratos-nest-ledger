package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerFixedOccurrenceService 移动端固定支出发生记录服务。
type LedgerFixedOccurrenceService struct {
	appv1.UnimplementedLedgerFixedOccurrenceServiceServer
	ledgerFixedOccurrenceCase *bizapp.LedgerFixedOccurrenceCase
}

// NewLedgerFixedOccurrenceService 创建移动端固定支出发生记录服务。
func NewLedgerFixedOccurrenceService(ledgerFixedOccurrenceCase *bizapp.LedgerFixedOccurrenceCase) *LedgerFixedOccurrenceService {
	return &LedgerFixedOccurrenceService{ledgerFixedOccurrenceCase: ledgerFixedOccurrenceCase}
}

// ListOccurrences 查询固定支出发生记录。
func (s *LedgerFixedOccurrenceService) ListOccurrences(ctx context.Context, req *appv1.ListLedgerFixedOccurrencesRequest) (*appv1.ListLedgerFixedOccurrencesResponse, error) {
	result, err := s.ledgerFixedOccurrenceCase.ListOccurrences(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListOccurrences %v", err))
		return nil, errorsx.WrapInternal(err, "查询固定支出发生记录失败")
	}
	return result, nil
}

// ConfirmOccurrence 确认固定支出发生记录。
func (s *LedgerFixedOccurrenceService) ConfirmOccurrence(ctx context.Context, req *appv1.ConfirmLedgerFixedOccurrenceRequest) (*appv1.ConfirmLedgerFixedOccurrenceResponse, error) {
	result, err := s.ledgerFixedOccurrenceCase.ConfirmOccurrence(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ConfirmOccurrence %v", err))
		return nil, errorsx.WrapInternal(err, "确认固定支出发生记录失败")
	}
	return result, nil
}

// SkipOccurrence 跳过固定支出发生记录。
func (s *LedgerFixedOccurrenceService) SkipOccurrence(ctx context.Context, req *appv1.SkipLedgerFixedOccurrenceRequest) (*appv1.SkipLedgerFixedOccurrenceResponse, error) {
	result, err := s.ledgerFixedOccurrenceCase.SkipOccurrence(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("SkipOccurrence %v", err))
		return nil, errorsx.WrapInternal(err, "跳过固定支出发生记录失败")
	}
	return result, nil
}
