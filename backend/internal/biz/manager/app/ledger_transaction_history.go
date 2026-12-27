package app

import (
	"context"
	"strconv"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// LedgerTransactionHistoryCase 负责交易修改历史查询。
type LedgerTransactionHistoryCase struct {
	*biz.BaseCase
	historyRepo     *data.LedgerTransactionHistoryRepository
	transactionRepo *data.LedgerTransactionRepository
}

// NewLedgerTransactionHistoryCase 创建交易修改历史业务实例。
func NewLedgerTransactionHistoryCase(baseCase *biz.BaseCase, historyRepo *data.LedgerTransactionHistoryRepository, transactionRepo *data.LedgerTransactionRepository) *LedgerTransactionHistoryCase {
	return &LedgerTransactionHistoryCase{BaseCase: baseCase, historyRepo: historyRepo, transactionRepo: transactionRepo}
}

// ListHistories 查询当前用户交易的修改历史。
func (c *LedgerTransactionHistoryCase) ListHistories(ctx context.Context, req *appv1.ListLedgerTransactionHistoriesRequest) (*appv1.ListLedgerTransactionHistoriesResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var transaction *models.LedgerTransaction
	transaction, err = c.transactionRepo.FindByID(ctx, req.GetTransactionId())
	if err != nil {
		return nil, err
	}
	if transaction.TenantID != authInfo.TenantId || transaction.CreatedBy != authInfo.UserId {
		return nil, errorsx.PermissionDenied("无权查看该交易历史")
	}
	var offset, pageSize int
	offset, pageSize, err = parseLedgerPage(req.GetPageToken(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	query := c.historyRepo.Query(ctx).LedgerTransactionHistory
	var items []*models.LedgerTransactionHistory
	items, err = query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.TransactionID.Eq(transaction.ID)).
		Order(query.ChangedAt.Desc(), query.ID.Desc()).Offset(offset).Limit(pageSize + 1).Find()
	if err != nil {
		return nil, err
	}
	next := ""
	if len(items) > pageSize {
		items = items[:pageSize]
		next = strconv.Itoa(offset + pageSize)
	}
	result := make([]*appv1.LedgerTransactionHistoryItem, 0, len(items))
	for _, item := range items {
		result = append(result, &appv1.LedgerTransactionHistoryItem{Id: item.ID, TransactionId: item.TransactionID, Action: item.Action, BeforeSnapshot: item.BeforeSnapshot, AfterSnapshot: item.AfterSnapshot, ChangedAt: formatLedgerTime(item.ChangedAt), ChangeReason: item.ChangeReason})
	}
	return &appv1.ListLedgerTransactionHistoriesResponse{Items: result, NextPageToken: next}, nil
}
