package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerTransactionHistoryService 移动端交易历史服务。
type LedgerTransactionHistoryService struct {
	appv1.UnimplementedLedgerTransactionHistoryServiceServer
	ledgerTransactionHistoryCase *bizapp.LedgerTransactionHistoryCase
}

// NewLedgerTransactionHistoryService 创建移动端交易历史服务。
func NewLedgerTransactionHistoryService(ledgerTransactionHistoryCase *bizapp.LedgerTransactionHistoryCase) *LedgerTransactionHistoryService {
	return &LedgerTransactionHistoryService{ledgerTransactionHistoryCase: ledgerTransactionHistoryCase}
}

// ListHistories 查询交易修改历史。
func (s *LedgerTransactionHistoryService) ListHistories(ctx context.Context, req *appv1.ListLedgerTransactionHistoriesRequest) (*appv1.ListLedgerTransactionHistoriesResponse, error) {
	result, err := s.ledgerTransactionHistoryCase.ListHistories(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListHistories %v", err))
		return nil, errorsx.WrapInternal(err, "查询交易历史失败")
	}
	return result, nil
}
