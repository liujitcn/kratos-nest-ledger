package v1

import (
	"context"
	"fmt"

	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	biz "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"

	"github.com/go-kratos/kratos/v3/log"
)

// LedgerTransactionService 是管理端交易流水查询服务。
type LedgerTransactionService struct {
	adminv1.UnimplementedLedgerTransactionServiceServer
	transactionCase *biz.LedgerTransactionCase
}

// NewLedgerTransactionService 创建管理端交易流水查询服务。
func NewLedgerTransactionService(transactionCase *biz.LedgerTransactionCase) *LedgerTransactionService {
	return &LedgerTransactionService{transactionCase: transactionCase}
}

// PageLedgerTransaction 分页查询管理端交易流水。
func (s *LedgerTransactionService) PageLedgerTransaction(ctx context.Context, req *adminv1.PageLedgerTransactionRequest) (*adminv1.PageLedgerTransactionResponse, error) {
	result, err := s.transactionCase.PageLedgerTransaction(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PageLedgerTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "查询交易流水分页列表失败")
	}
	return result, nil
}

// GetLedgerTransaction 查询管理端交易流水详情。
func (s *LedgerTransactionService) GetLedgerTransaction(ctx context.Context, req *adminv1.GetLedgerTransactionRequest) (*adminv1.LedgerTransaction, error) {
	result, err := s.transactionCase.GetLedgerTransaction(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("GetLedgerTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "查询交易流水详情失败")
	}
	return result, nil
}
