package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerTransactionService 移动端交易流水服务。
type LedgerTransactionService struct {
	appv1.UnimplementedLedgerTransactionServiceServer
	ledgerTransactionCase *bizapp.LedgerTransactionCase
}

// NewLedgerTransactionService 创建移动端交易流水服务。
func NewLedgerTransactionService(ledgerTransactionCase *bizapp.LedgerTransactionCase) *LedgerTransactionService {
	return &LedgerTransactionService{ledgerTransactionCase: ledgerTransactionCase}
}

// ListTransactions 查询交易流水。
func (s *LedgerTransactionService) ListTransactions(ctx context.Context, req *appv1.ListLedgerTransactionsRequest) (*appv1.ListLedgerTransactionsResponse, error) {
	result, err := s.ledgerTransactionCase.ListTransactions(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListTransactions %v", err))
		return nil, errorsx.WrapInternal(err, "查询交易流水失败")
	}
	return result, nil
}

// GetTransaction 查询交易详情。
func (s *LedgerTransactionService) GetTransaction(ctx context.Context, req *appv1.GetLedgerTransactionRequest) (*appv1.GetLedgerTransactionResponse, error) {
	result, err := s.ledgerTransactionCase.GetTransaction(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "查询交易详情失败")
	}
	return result, nil
}

// CreateTransaction 创建交易流水。
func (s *LedgerTransactionService) CreateTransaction(ctx context.Context, req *appv1.CreateLedgerTransactionRequest) (*appv1.CreateLedgerTransactionResponse, error) {
	result, err := s.ledgerTransactionCase.CreateTransaction(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreateTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "创建交易流水失败")
	}
	return result, nil
}

// UpdateTransaction 更新交易流水。
func (s *LedgerTransactionService) UpdateTransaction(ctx context.Context, req *appv1.UpdateLedgerTransactionRequest) (*appv1.UpdateLedgerTransactionResponse, error) {
	result, err := s.ledgerTransactionCase.UpdateTransaction(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("UpdateTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "更新交易流水失败")
	}
	return result, nil
}

// DeleteTransaction 删除交易流水。
func (s *LedgerTransactionService) DeleteTransaction(ctx context.Context, req *appv1.DeleteLedgerTransactionRequest) (*appv1.DeleteLedgerTransactionResponse, error) {
	result, err := s.ledgerTransactionCase.DeleteTransaction(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("DeleteTransaction %v", err))
		return nil, errorsx.WrapInternal(err, "删除交易流水失败")
	}
	return result, nil
}
