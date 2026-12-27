package app

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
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
	ledgerOccurrenceAuto    = int32(commonv1.LedgerFixedOccurrenceStatus_LEDGER_FIXED_OCCURRENCE_STATUS_AUTO_BOOKED)
	ledgerOccurrenceSkipped = int32(commonv1.LedgerFixedOccurrenceStatus_LEDGER_FIXED_OCCURRENCE_STATUS_SKIPPED)

	fixedRuleBatchSize    = 100
	fixedRuleCatchUpLimit = 31
)

// LedgerFixedOccurrenceCase 负责固定支出发生记录业务。
type LedgerFixedOccurrenceCase struct {
	*biz.BaseCase
	tx              data.Transaction
	occurrenceRepo  *data.LedgerFixedOccurrenceRepository
	ruleRepo        *data.LedgerFixedRuleRepository
	transactionRepo *data.LedgerTransactionRepository
	historyRepo     *data.LedgerTransactionHistoryRepository
	scanAfterID     atomic.Int64
}

// NewLedgerFixedOccurrenceCase 创建固定支出发生记录业务实例。
func NewLedgerFixedOccurrenceCase(baseCase *biz.BaseCase, tx data.Transaction, occurrenceRepo *data.LedgerFixedOccurrenceRepository, ruleRepo *data.LedgerFixedRuleRepository, transactionRepo *data.LedgerTransactionRepository, historyRepo *data.LedgerTransactionHistoryRepository) *LedgerFixedOccurrenceCase {
	return &LedgerFixedOccurrenceCase{BaseCase: baseCase, tx: tx, occurrenceRepo: occurrenceRepo, ruleRepo: ruleRepo, transactionRepo: transactionRepo, historyRepo: historyRepo}
}

// ScanDueRules 按本地日期分批扫描各租户的到期规则，返回成功提交的新记录数和各规则错误。
func (c *LedgerFixedOccurrenceCase) ScanDueRules(ctx context.Context, now time.Time) (int, error) {
	tomorrow := fixedRuleDate(now.Local()).AddDate(0, 0, 1)
	r := c.ruleRepo.Query(ctx).LedgerFixedRule
	rules, err := r.WithContext(ctx).Select(r.ID).Where(r.Enabled.Eq(ledgerStatusActive),
		r.NextOccurrenceOn.Lt(tomorrow), r.ID.Gt(c.scanAfterID.Load())).Order(r.ID.Asc()).Limit(fixedRuleBatchSize + 1).Find()
	if err != nil {
		return 0, err
	}
	// 游标仅用于轮转，避免整批坏规则或大量积压长期挡住后续规则。重启后由库内日期去重。
	var cursor int64
	if len(rules) > fixedRuleBatchSize {
		rules = rules[:fixedRuleBatchSize]
		cursor = rules[len(rules)-1].ID
	}
	c.scanAfterID.Store(cursor)
	total := 0
	var failures []error
	for _, rule := range rules {
		if err = ctx.Err(); err != nil {
			failures = append(failures, err)
			break
		}
		var count int
		err = c.tx.Transaction(ctx, func(ctx context.Context) error {
			count, err = c.generateDueOccurrences(ctx, rule.ID, tomorrow, now)
			return err
		})
		if err != nil {
			failures = append(failures, fmt.Errorf("固定支出规则 %d: %w", rule.ID, err))
			continue
		}
		total += count
	}
	return total, errors.Join(failures...)
}

// generateDueOccurrences 锁定后复查规则，在同一事务内补齐缺失日期并推进下次发生日。
func (c *LedgerFixedOccurrenceCase) generateDueOccurrences(ctx context.Context, id int64, tomorrow, now time.Time) (int, error) {
	q := c.ruleRepo.Query(ctx)
	r := q.LedgerFixedRule
	rule, err := r.WithContext(ctx).Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Where(r.ID.Eq(id), r.Enabled.Eq(ledgerStatusActive), r.NextOccurrenceOn.Lt(tomorrow)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if err = validateFixedRuleSchedule(rule.Frequency, rule.Action, rule.NextOccurrenceOn); err != nil {
		return 0, err
	}
	if rule.Amount <= 0 {
		return 0, errorsx.InvalidArgument("固定支出金额无效")
	}
	var anchor time.Time
	anchor, err = fixedRuleAnchor(ctx, q, rule)
	if err != nil {
		return 0, err
	}
	next := fixedRuleDate(rule.NextOccurrenceOn)
	dates := make([]time.Time, 0, fixedRuleCatchUpLimit)
	for next.Before(tomorrow) && len(dates) < fixedRuleCatchUpLimit {
		dates = append(dates, next)
		next = fixedRuleOnOrAfter(anchor, rule.Frequency, next.AddDate(0, 0, 1))
	}
	// 编辑可能将下次日期调回已处理区间。保留原状态，唯一索引兜底并发写入。
	o := q.LedgerFixedOccurrence
	var existing []*models.LedgerFixedOccurrence
	existing, err = o.WithContext(ctx).Select(o.OccurrenceOn).Where(o.TenantID.Eq(rule.TenantID), o.RuleID.Eq(rule.ID),
		o.UserID.Eq(rule.UserID), o.OccurrenceOn.In(dates...)).Find()
	if err != nil {
		return 0, err
	}
	seen := make(map[time.Time]bool, len(existing))
	for _, item := range existing {
		seen[fixedRuleDate(item.OccurrenceOn)] = true
	}
	count := 0
	for _, day := range dates {
		if seen[day] {
			continue
		}
		item := &models.LedgerFixedOccurrence{
			TenantID: rule.TenantID, RuleID: rule.ID, UserID: rule.UserID, OccurrenceOn: day,
			Status: ledgerOccurrencePending, IdempotencyKey: fmt.Sprintf("fixed:%d:%s", rule.ID, formatLedgerDate(day)),
			CreatedAt: now, UpdatedAt: now,
		}
		if rule.Action == ledgerFixedAuto {
			if err = c.bookOccurrence(ctx, item, rule, now); err != nil {
				return 0, err
			}
			item.Status = ledgerOccurrenceAuto
		}
		if err = c.occurrenceRepo.Create(ctx, item); err != nil {
			return 0, err
		}
		count++
	}
	_, err = r.WithContext(ctx).Where(r.ID.Eq(rule.ID), r.TenantID.Eq(rule.TenantID), r.UserID.Eq(rule.UserID)).
		UpdateSimple(r.NextOccurrenceOn.Value(next), r.UpdatedAt.Value(now))
	return count, err
}

// ListOccurrences 保留已删除规则的名称，已入账记录按对应交易展示实际金额。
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
	var transactionIDs []int64
	for _, item := range items {
		ids = append(ids, item.RuleID)
		if item.TransactionID > 0 {
			transactionIDs = append(transactionIDs, item.TransactionID)
		}
	}
	amounts := make(map[int64]int64, len(transactionIDs))
	if len(transactionIDs) > 0 {
		tx := c.transactionRepo.Query(ctx).LedgerTransaction
		var transactions []*models.LedgerTransaction
		transactions, err = tx.WithContext(ctx).Unscoped().Select(tx.ID, tx.Amount).Where(tx.TenantID.Eq(authInfo.TenantId),
			tx.CreatedBy.Eq(authInfo.UserId), tx.ID.In(transactionIDs...)).Find()
		if err != nil {
			return nil, err
		}
		for _, transaction := range transactions {
			amounts[transaction.ID] = transaction.Amount
		}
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
		amount, booked := amounts[item.TransactionID]
		if !booked {
			amount = rule.Amount
		}
		response.Items = append(response.Items, &appv1.LedgerFixedOccurrenceItem{
			Id: item.ID, RuleId: rule.ID, RuleName: rule.Name, Amount: amount,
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
			if err = c.bookOccurrence(ctx, item, rule, now); err != nil {
				return err
			}
			amount = rule.Amount
		}
		item.Status = status
		item.ConfirmedBy = item.UserID
		item.ConfirmedAt = &now
		item.UpdatedAt = now
		return c.occurrenceRepo.UpdateByID(ctx, item)
	})
	return item, amount, err
}

// bookOccurrence 在调用方事务中按发生日入账，人工确认和自动记账共用同一份创建快照逻辑。
func (c *LedgerFixedOccurrenceCase) bookOccurrence(ctx context.Context, item *models.LedgerFixedOccurrence, rule *models.LedgerFixedRule, now time.Time) error {
	transaction := &models.LedgerTransaction{
		TenantID: item.TenantID, Direction: ledgerDirectionExpense, CategoryID: rule.CategoryID,
		PaymentChannelID: rule.PaymentChannelID, Amount: rule.Amount, AttachmentPaths: "[]",
		CreatedBy: item.UserID, UpdatedBy: item.UserID, CreatedAt: fixedRuleDate(item.OccurrenceOn), UpdatedAt: now,
	}
	err := c.transactionRepo.Create(ctx, transaction)
	if err != nil {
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
	return nil
}
