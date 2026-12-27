package app

import (
	"context"
	"errors"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/query"
	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	ledgerFixedDaily   = int32(appv1.LedgerFixedRuleFrequency_LEDGER_FIXED_RULE_FREQUENCY_DAILY)
	ledgerFixedWeekly  = int32(appv1.LedgerFixedRuleFrequency_LEDGER_FIXED_RULE_FREQUENCY_WEEKLY)
	ledgerFixedMonthly = int32(appv1.LedgerFixedRuleFrequency_LEDGER_FIXED_RULE_FREQUENCY_MONTHLY)
	ledgerFixedYearly  = int32(appv1.LedgerFixedRuleFrequency_LEDGER_FIXED_RULE_FREQUENCY_YEARLY)
	ledgerFixedConfirm = int32(appv1.LedgerFixedRuleAction_LEDGER_FIXED_RULE_ACTION_CONFIRM)
	ledgerFixedAuto    = int32(appv1.LedgerFixedRuleAction_LEDGER_FIXED_RULE_ACTION_AUTO)
)

// LedgerFixedRuleCase 负责固定支出规则业务。
type LedgerFixedRuleCase struct {
	*biz.BaseCase
	tx           data.Transaction
	repo         *data.LedgerFixedRuleRepository
	categoryRepo *data.LedgerCategoryRepository
	channelRepo  *data.LedgerPaymentChannelRepository
}

// NewLedgerFixedRuleCase 创建固定支出规则业务实例。
func NewLedgerFixedRuleCase(baseCase *biz.BaseCase, tx data.Transaction, repo *data.LedgerFixedRuleRepository, categoryRepo *data.LedgerCategoryRepository, channelRepo *data.LedgerPaymentChannelRepository) *LedgerFixedRuleCase {
	return &LedgerFixedRuleCase{BaseCase: baseCase, tx: tx, repo: repo, categoryRepo: categoryRepo, channelRepo: channelRepo}
}

// ListRules 查询当前用户固定支出规则。
func (c *LedgerFixedRuleCase) ListRules(ctx context.Context, req *appv1.ListLedgerFixedRulesRequest) (*appv1.ListLedgerFixedRulesResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	query := c.repo.Query(ctx).LedgerFixedRule
	do := query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.UserID.Eq(authInfo.UserId))
	if !req.GetIncludeDisabled() {
		do = do.Where(query.Enabled.Eq(ledgerStatusActive))
	}
	var items []*models.LedgerFixedRule
	items, err = do.Order(query.NextOccurrenceOn.Asc(), query.ID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	categoryIDs := make([]int64, 0, len(items))
	channelIDs := make([]int64, 0, len(items))
	for _, item := range items {
		categoryIDs = append(categoryIDs, item.CategoryID)
		if item.PaymentChannelID > 0 {
			channelIDs = append(channelIDs, item.PaymentChannelID)
		}
	}
	var categories map[int64]*models.LedgerCategory
	var channels map[int64]string
	categories, channels, err = ledgerTransactionLabels(ctx, c.repo.Query(ctx), authInfo.TenantId, categoryIDs, channelIDs)
	if err != nil {
		return nil, err
	}
	result := make([]*appv1.LedgerFixedRuleItem, 0, len(items))
	for _, item := range items {
		result = append(result, ledgerFixedRuleItem(item, categories[item.CategoryID].Name, channels[item.PaymentChannelID]))
	}
	return &appv1.ListLedgerFixedRulesResponse{Items: result}, nil
}

// GetRule 查询固定支出规则详情。
func (c *LedgerFixedRuleCase) GetRule(ctx context.Context, req *appv1.GetLedgerFixedRuleRequest) (*appv1.GetLedgerFixedRuleResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerFixedRule
	item, err = c.repo.FindByID(ctx, req.GetRuleId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId || item.UserID != authInfo.UserId {
		return nil, errorsx.PermissionDenied("无权查看该固定支出规则")
	}
	var categoryName, channelName string
	categoryName, channelName, err = c.ruleLabels(ctx, item, item.CategoryID, item.PaymentChannelID)
	if err != nil {
		return nil, err
	}
	return &appv1.GetLedgerFixedRuleResponse{Rule: ledgerFixedRuleItem(item, categoryName, channelName)}, nil
}

// CreateRule 创建固定支出规则。
func (c *LedgerFixedRuleCase) CreateRule(ctx context.Context, req *appv1.CreateLedgerFixedRuleRequest) (*appv1.CreateLedgerFixedRuleResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	dataValue := req.GetRule()
	var next time.Time
	next, err = parseFixedRuleData(dataValue)
	if err != nil {
		return nil, err
	}
	item := &models.LedgerFixedRule{TenantID: authInfo.TenantId, UserID: authInfo.UserId, Name: dataValue.GetName(), Amount: dataValue.GetAmount(), CategoryID: dataValue.GetCategoryId(), PaymentChannelID: dataValue.GetPaymentChannelId(), Frequency: int32(dataValue.GetFrequency()), RuleText: dataValue.GetRuleText(), NextOccurrenceOn: next, Action: int32(dataValue.GetAction()), Enabled: ledgerStatusActive, CreatedBy: authInfo.UserId, UpdatedBy: authInfo.UserId, CreatedAt: timeNow(), UpdatedAt: timeNow()}
	var categoryName, channelName string
	categoryName, channelName, err = c.ruleLabels(ctx, item, dataValue.GetCategoryId(), dataValue.GetPaymentChannelId())
	if err != nil {
		return nil, err
	}
	if err = c.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return &appv1.CreateLedgerFixedRuleResponse{Rule: ledgerFixedRuleItem(item, categoryName, channelName)}, nil
}

// UpdateRule 与到期扫描串行更新规则，保留锁内读取的启停状态。
func (c *LedgerFixedRuleCase) UpdateRule(ctx context.Context, req *appv1.UpdateLedgerFixedRuleRequest) (*appv1.UpdateLedgerFixedRuleResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	form := req.GetRule()
	var next time.Time
	next, err = parseFixedRuleData(form)
	if err != nil {
		return nil, err
	}
	var item *models.LedgerFixedRule
	var categoryName, channelName string
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		item, err = c.lockOwnedRule(ctx, req.GetRuleId(), authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		categoryName, channelName, err = c.ruleLabels(ctx, item, form.GetCategoryId(), form.GetPaymentChannelId())
		if err != nil {
			return err
		}
		item.Name = form.GetName()
		item.Amount = form.GetAmount()
		item.CategoryID = form.GetCategoryId()
		item.PaymentChannelID = form.GetPaymentChannelId()
		item.Frequency = int32(form.GetFrequency())
		item.RuleText = form.GetRuleText()
		item.NextOccurrenceOn = next
		item.Action = int32(form.GetAction())
		item.UpdatedBy = authInfo.UserId
		item.UpdatedAt = timeNow()
		r := c.repo.Query(ctx).LedgerFixedRule
		_, err = r.WithContext(ctx).Where(r.ID.Eq(item.ID)).Select(r.Name, r.Amount, r.CategoryID, r.PaymentChannelID,
			r.Frequency, r.RuleText, r.NextOccurrenceOn, r.Action, r.UpdatedBy, r.UpdatedAt).Updates(item)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &appv1.UpdateLedgerFixedRuleResponse{Rule: ledgerFixedRuleItem(item, categoryName, channelName)}, nil
}

// DeleteRule 软删除本人规则，同时跳过尚未处理的发生记录，保留历史账目。
func (c *LedgerFixedRuleCase) DeleteRule(ctx context.Context, id int64) error {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	return c.tx.Transaction(ctx, func(ctx context.Context) error {
		q := c.repo.Query(ctx)
		r := q.LedgerFixedRule
		var result gen.ResultInfo
		result, err = r.WithContext(ctx).Where(r.ID.Eq(id), r.TenantID.Eq(authInfo.TenantId), r.UserID.Eq(authInfo.UserId)).Delete()
		if err != nil {
			return err
		}
		if result.RowsAffected != 1 {
			return errorsx.PermissionDenied("只能删除自己的固定支出规则")
		}
		o := q.LedgerFixedOccurrence
		now := timeNow()
		_, err = o.WithContext(ctx).Where(o.TenantID.Eq(authInfo.TenantId), o.UserID.Eq(authInfo.UserId),
			o.RuleID.Eq(id), o.Status.Eq(ledgerOccurrencePending)).UpdateSimple(
			o.Status.Value(ledgerOccurrenceSkipped), o.ConfirmedBy.Value(authInfo.UserId), o.ConfirmedAt.Value(now),
		)
		return err
	})
}

// SetRuleStatus 暂停保留原计划，恢复时跳到今天或之后的首个计划日。
func (c *LedgerFixedRuleCase) SetRuleStatus(ctx context.Context, req *appv1.SetLedgerFixedRuleStatusRequest) (*appv1.SetLedgerFixedRuleStatusResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var item *models.LedgerFixedRule
		item, err = c.lockOwnedRule(ctx, req.GetRuleId(), authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		if (item.Enabled == ledgerStatusActive) == req.GetEnabled() {
			return nil
		}
		now := timeNow()
		item.Enabled = ledgerStatusArchived
		if req.GetEnabled() {
			if err = validateFixedRuleSchedule(item.Frequency, item.Action, item.NextOccurrenceOn); err != nil {
				return err
			}
			today := fixedRuleDate(now)
			if fixedRuleDate(item.NextOccurrenceOn).Before(today) {
				var anchor time.Time
				anchor, err = fixedRuleAnchor(ctx, c.repo.Query(ctx), item)
				if err != nil {
					return err
				}
				item.NextOccurrenceOn = fixedRuleOnOrAfter(anchor, item.Frequency, today)
			}
			item.Enabled = ledgerStatusActive
		}
		r := c.repo.Query(ctx).LedgerFixedRule
		_, err = r.WithContext(ctx).Where(r.ID.Eq(item.ID)).UpdateSimple(r.Enabled.Value(item.Enabled),
			r.NextOccurrenceOn.Value(item.NextOccurrenceOn), r.UpdatedBy.Value(authInfo.UserId), r.UpdatedAt.Value(now))
		return err
	})
	if err != nil {
		return nil, err
	}
	return &appv1.SetLedgerFixedRuleStatusResponse{RuleId: req.GetRuleId(), Enabled: req.GetEnabled()}, nil
}

// lockOwnedRule 在事务内锁定当前租户和用户的未删除规则。
func (c *LedgerFixedRuleCase) lockOwnedRule(ctx context.Context, id, tenantID, userID int64) (*models.LedgerFixedRule, error) {
	r := c.repo.Query(ctx).LedgerFixedRule
	item, err := r.WithContext(ctx).Where(r.ID.Eq(id), r.TenantID.Eq(tenantID), r.UserID.Eq(userID)).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errorsx.PermissionDenied("只能修改自己的固定支出规则")
	}
	return item, err
}

// ruleLabels 允许原规则继续展示已删除的引用，新增或改选时只接受当前用户可用的选项。
func (c *LedgerFixedRuleCase) ruleLabels(ctx context.Context, item *models.LedgerFixedRule, categoryID, channelID int64) (string, string, error) {
	q := c.categoryRepo.Query(ctx).LedgerCategory
	categories := q.WithContext(ctx).Where(q.ID.Eq(categoryID), q.TenantID.Eq(item.TenantID))
	if item.ID != 0 && categoryID == item.CategoryID {
		categories = categories.Unscoped()
	} else {
		categories = categories.Where(q.Status.Eq(ledgerStatusActive), q.Direction.Eq(ledgerDirectionExpense))
	}
	category, err := categories.First()
	if err != nil {
		return "", "", errorsx.InvalidArgument("记账类目不存在").WithCause(err)
	}
	if category.OwnerType != ledgerOwnerTypeSystem && (category.OwnerType != ledgerOwnerTypeUser || category.CreatedBy != item.UserID) {
		return "", "", errorsx.InvalidArgument("记账类目不可用")
	}
	if channelID == 0 {
		return category.Name, "", nil
	}
	p := c.channelRepo.Query(ctx).LedgerPaymentChannel
	channels := p.WithContext(ctx).Where(p.ID.Eq(channelID), p.TenantID.Eq(item.TenantID))
	if item.ID != 0 && channelID == item.PaymentChannelID {
		channels = channels.Unscoped()
	} else {
		channels = channels.Where(p.Status.Eq(ledgerStatusActive))
	}
	var channel *models.LedgerPaymentChannel
	channel, err = channels.First()
	if err != nil {
		return "", "", errorsx.InvalidArgument("支付渠道不存在").WithCause(err)
	}
	if channel.OwnerType != ledgerOwnerTypeSystem && (channel.OwnerType != ledgerOwnerTypeUser || channel.CreatedBy != item.UserID) {
		return "", "", errorsx.InvalidArgument("支付渠道不可用")
	}
	return category.Name, channel.Name, nil
}

// parseFixedRuleData 校验写入参数，将客户端时间归到本地日历日。
func parseFixedRuleData(form *appv1.LedgerFixedRuleData) (time.Time, error) {
	if form.GetName() == "" || form.GetAmount() <= 0 {
		return time.Time{}, errorsx.InvalidArgument("固定支出规则参数无效")
	}
	next, err := parseLedgerDateTime(form.GetNextOccurrenceOn())
	if err != nil {
		return time.Time{}, err
	}
	next = fixedRuleDate(next.Local())
	return next, validateFixedRuleSchedule(int32(form.GetFrequency()), int32(form.GetAction()), next)
}

// validateFixedRuleSchedule 拒绝不支持的周期、动作和空日期，扫描存量数据时同样校验。
func validateFixedRuleSchedule(frequency, action int32, next time.Time) error {
	switch frequency {
	case ledgerFixedDaily, ledgerFixedWeekly, ledgerFixedMonthly, ledgerFixedYearly:
	default:
		return errorsx.InvalidArgument("固定支出周期无效")
	}
	if action != ledgerFixedConfirm && action != ledgerFixedAuto {
		return errorsx.InvalidArgument("固定支出到期处理方式无效")
	}
	if next.Year() <= 1 {
		return errorsx.InvalidArgument("固定支出下次日期无效")
	}
	return nil
}

// fixedRuleDate 按数据库 DATE 的年月日构造本地零点，不因驱动返回 UTC 而跨日。
func fixedRuleDate(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

// fixedRuleAnchor 仅在短月可能截断原日期时，沿连续发生记录找回原日号。
func fixedRuleAnchor(ctx context.Context, q *query.Query, rule *models.LedgerFixedRule) (time.Time, error) {
	next := fixedRuleDate(rule.NextOccurrenceOn)
	limit := 1
	switch {
	case rule.Frequency == ledgerFixedYearly && next.Month() == time.February && next.Day() == 28:
		// 整百非闰年会让相邻闰年相隔八年。
		limit = 7
	case rule.Frequency == ledgerFixedMonthly && next.Day() < 31 && next.AddDate(0, 0, 1).Day() == 1:
	default:
		return next, nil
	}
	o := q.LedgerFixedOccurrence
	items, err := o.WithContext(ctx).Select(o.OccurrenceOn).Where(o.TenantID.Eq(rule.TenantID), o.RuleID.Eq(rule.ID),
		o.UserID.Eq(rule.UserID), o.OccurrenceOn.Lt(next)).Order(o.OccurrenceOn.Desc()).Limit(limit).Find()
	if err != nil {
		return time.Time{}, err
	}
	for _, item := range items {
		previous := fixedRuleDate(item.OccurrenceOn)
		if !fixedRuleOnOrAfter(previous, rule.Frequency, previous.AddDate(0, 0, 1)).Equal(next) {
			break
		}
		next = previous
	}
	return next, nil
}

// fixedRuleOnOrAfter 从指定本地日期起找首个计划日，短月取月末，不用固定小时数跨天。
func fixedRuleOnOrAfter(anchor time.Time, frequency int32, from time.Time) time.Time {
	switch frequency {
	case ledgerFixedDaily:
		return from
	case ledgerFixedWeekly:
		return from.AddDate(0, 0, int(anchor.Weekday()-from.Weekday()+7)%7)
	}
	year, month, _ := from.Date()
	if frequency == ledgerFixedYearly {
		month = anchor.Month()
	}
	for {
		last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local)
		date := time.Date(year, month, min(anchor.Day(), last.Day()), 0, 0, 0, 0, time.Local)
		if !date.Before(from) {
			return date
		}
		if frequency == ledgerFixedYearly {
			year++
		} else {
			month++
		}
	}
}

// ledgerFixedRuleItem 使用已加载的类目和渠道组装规则信息。
func ledgerFixedRuleItem(item *models.LedgerFixedRule, categoryName, channelName string) *appv1.LedgerFixedRuleItem {
	return &appv1.LedgerFixedRuleItem{Id: item.ID, Name: item.Name, Amount: item.Amount, CategoryId: item.CategoryID, CategoryName: categoryName, PaymentChannelId: item.PaymentChannelID, PaymentChannelName: channelName, Frequency: appv1.LedgerFixedRuleFrequency(item.Frequency), RuleText: item.RuleText, NextOccurrenceOn: formatLedgerDate(item.NextOccurrenceOn), Action: appv1.LedgerFixedRuleAction(item.Action), Enabled: item.Enabled == ledgerStatusActive}
}
