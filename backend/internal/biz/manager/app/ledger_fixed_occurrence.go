package app

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ledgerOccurrencePending = int32(commonv1.LedgerFixedOccurrenceStatus_LEDGER_FIXED_OCCURRENCE_STATUS_PENDING)
	ledgerOccurrenceConfirm = int32(commonv1.LedgerFixedOccurrenceStatus_LEDGER_FIXED_OCCURRENCE_STATUS_CONFIRMED)
	ledgerOccurrenceSkipped = int32(commonv1.LedgerFixedOccurrenceStatus_LEDGER_FIXED_OCCURRENCE_STATUS_SKIPPED)
)

// LedgerFixedOccurrenceCase 负责固定支出发生记录业务。
type LedgerFixedOccurrenceCase struct {
	*biz.BaseCase
	tx              data.Transaction
	occurrenceRepo  *data.LedgerFixedOccurrenceRepository
	ruleRepo        *data.LedgerFixedRuleRepository
	transactionRepo *data.LedgerTransactionRepository
	historyRepo     *data.LedgerTransactionHistoryRepository
}

// NewLedgerFixedOccurrenceCase 创建固定支出发生记录业务实例。
func NewLedgerFixedOccurrenceCase(baseCase *biz.BaseCase, tx data.Transaction, occurrenceRepo *data.LedgerFixedOccurrenceRepository, ruleRepo *data.LedgerFixedRuleRepository, transactionRepo *data.LedgerTransactionRepository, historyRepo *data.LedgerTransactionHistoryRepository) *LedgerFixedOccurrenceCase {
	return &LedgerFixedOccurrenceCase{BaseCase: baseCase, tx: tx, occurrenceRepo: occurrenceRepo, ruleRepo: ruleRepo, transactionRepo: transactionRepo, historyRepo: historyRepo}
}

// ListOccurrences 查询当前用户固定支出发生记录，保留已删除规则的名称和金额。
func (c *LedgerFixedOccurrenceCase) ListOccurrences(ctx context.Context, req *appv1.ListLedgerFixedOccurrencesRequest) (*appv1.ListLedgerFixedOccurrencesResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	query := c.occurrenceRepo.Query(ctx).LedgerFixedOccurrence
	do := query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.UserID.Eq(authInfo.UserId))
	if req.GetStatus() > 0 {
		do = do.Where(query.Status.Eq(req.GetStatus()))
	}
	if req.GetStartDate() != "" || req.GetEndDate() != "" {
		var start, end time.Time
		start, end, err = parseLedgerDateRange("", req.GetStartDate(), req.GetEndDate())
		if err != nil {
			return nil, err
		}
		do = do.Where(query.OccurrenceOn.Gte(start), query.OccurrenceOn.Lt(end))
	}
	var offset, pageSize int
	offset, pageSize, err = parseLedgerPage(req.GetPageToken(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	var items []*models.LedgerFixedOccurrence
	items, err = do.Order(query.OccurrenceOn.Desc(), query.ID.Desc()).Offset(offset).Limit(pageSize + 1).Find()
	if err != nil {
		return nil, err
	}
	response := &appv1.ListLedgerFixedOccurrencesResponse{}
	if len(items) == 0 {
		return response, nil
	}
	if len(items) > pageSize {
		items = items[:pageSize]
		response.NextPageToken = strconv.Itoa(offset + pageSize)
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.RuleID)
	}
	r := c.ruleRepo.Query(ctx).LedgerFixedRule
	var rules []*models.LedgerFixedRule
	rules, err = r.WithContext(ctx).Unscoped().Select(r.ID, r.Name, r.Amount).
		Where(r.TenantID.Eq(authInfo.TenantId), r.UserID.Eq(authInfo.UserId), r.ID.In(ids...)).Find()
	if err != nil {
		return nil, err
	}
	byID := make(map[int64]*models.LedgerFixedRule, len(rules))
	for _, rule := range rules {
		byID[rule.ID] = rule
	}
	for _, item := range items {
		rule := byID[item.RuleID]
		if rule == nil {
			return nil, errorsx.InvalidArgument("固定支出规则不存在")
		}
		response.Items = append(response.Items, &appv1.LedgerFixedOccurrenceItem{
			Id: item.ID, RuleId: rule.ID, RuleName: rule.Name, Amount: rule.Amount,
			OccurrenceOn: formatLedgerDate(item.OccurrenceOn), Status: item.Status,
			TransactionId: item.TransactionID, ErrorMessage: item.ErrorMessage,
		})
	}
	return response, nil
}

// ConfirmOccurrence 确认固定支出，同一发生记录重复提交只返回已生成的交易。
func (c *LedgerFixedOccurrenceCase) ConfirmOccurrence(ctx context.Context, req *appv1.ConfirmLedgerFixedOccurrenceRequest) (*appv1.ConfirmLedgerFixedOccurrenceResponse, error) {
	item, amount, err := c.processOccurrence(ctx, req.GetOccurrenceId(), ledgerOccurrenceConfirm)
	if err != nil {
		return nil, err
	}
	return &appv1.ConfirmLedgerFixedOccurrenceResponse{OccurrenceId: item.ID, Status: item.Status, TransactionId: item.TransactionID, Amount: amount}, nil
}

// SkipOccurrence 跳过固定支出，同一发生记录重复提交返回已跳过状态。
func (c *LedgerFixedOccurrenceCase) SkipOccurrence(ctx context.Context, req *appv1.SkipLedgerFixedOccurrenceRequest) (*appv1.SkipLedgerFixedOccurrenceResponse, error) {
	item, _, err := c.processOccurrence(ctx, req.GetOccurrenceId(), ledgerOccurrenceSkipped)
	if err != nil {
		return nil, err
	}
	return &appv1.SkipLedgerFixedOccurrenceResponse{OccurrenceId: item.ID, Status: item.Status}, nil
}

// processOccurrence 在同一行锁内校验状态、生成账目并更新发生记录，避免确认和跳过互相覆盖。
func (c *LedgerFixedOccurrenceCase) processOccurrence(ctx context.Context, id int64, status int32) (*models.LedgerFixedOccurrence, int64, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, 0, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerFixedOccurrence
	var amount int64
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		q := c.occurrenceRepo.Query(ctx).LedgerFixedOccurrence
		item, err = q.WithContext(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
			Where(q.ID.Eq(id), q.TenantID.Eq(authInfo.TenantId), q.UserID.Eq(authInfo.UserId)).First()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorsx.PermissionDenied("只能处理自己的固定支出")
		}
		if err != nil {
			return err
		}
		if item.Status == status {
			if status == ledgerOccurrenceSkipped {
				return nil
			}
			tx := c.transactionRepo.Query(ctx).LedgerTransaction
			var booked *models.LedgerTransaction
			booked, err = tx.WithContext(ctx).Where(tx.ID.Eq(item.TransactionID), tx.TenantID.Eq(item.TenantID), tx.CreatedBy.Eq(item.UserID)).First()
			if err != nil {
				return err
			}
			amount = booked.Amount
			return nil
		}
		if item.Status != ledgerOccurrencePending || item.TransactionID > 0 {
			return errorsx.InvalidArgument("固定支出发生记录已处理")
		}
		now := timeNow()
		if status == ledgerOccurrenceConfirm {
			r := c.ruleRepo.Query(ctx).LedgerFixedRule
			var rule *models.LedgerFixedRule
			rule, err = r.WithContext(ctx).Where(r.ID.Eq(item.RuleID), r.TenantID.Eq(item.TenantID), r.UserID.Eq(item.UserID)).First()
			if err != nil {
				return err
			}
			transaction := &models.LedgerTransaction{
				TenantID: item.TenantID, Direction: ledgerDirectionExpense, CategoryID: rule.CategoryID,
				PaymentChannelID: rule.PaymentChannelID, Amount: rule.Amount, AttachmentPaths: "[]",
				CreatedBy: item.UserID, UpdatedBy: item.UserID, CreatedAt: item.OccurrenceOn, UpdatedAt: now,
			}
			if err = c.transactionRepo.Create(ctx, transaction); err != nil {
				return err
			}
			var history *models.LedgerTransactionHistory
			history, err = newTransactionCreateHistory(transaction, now)
			if err != nil {
				return err
			}
			if err = c.historyRepo.Create(ctx, history); err != nil {
				return err
			}
			item.TransactionID = transaction.ID
			amount = transaction.Amount
		}
		item.Status = status
		item.ConfirmedBy = item.UserID
		item.ConfirmedAt = &now
		item.UpdatedAt = now
		return c.occurrenceRepo.UpdateByID(ctx, item)
	})
	return item, amount, err
}
