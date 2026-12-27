package app

import (
	"context"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gen"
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
	if dataValue == nil || dataValue.GetName() == "" || dataValue.GetAmount() <= 0 {
		return nil, errorsx.InvalidArgument("固定支出规则参数无效")
	}
	var next time.Time
	next, err = parseLedgerDateTime(dataValue.GetNextOccurrenceOn())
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

// UpdateRule 更新固定支出规则。
func (c *LedgerFixedRuleCase) UpdateRule(ctx context.Context, req *appv1.UpdateLedgerFixedRuleRequest) (*appv1.UpdateLedgerFixedRuleResponse, error) {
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
		return nil, errorsx.PermissionDenied("只能修改自己的固定支出规则")
	}
	dataValue := req.GetRule()
	if dataValue == nil || dataValue.GetName() == "" || dataValue.GetAmount() <= 0 {
		return nil, errorsx.InvalidArgument("固定支出规则参数无效")
	}
	var next time.Time
	next, err = parseLedgerDateTime(dataValue.GetNextOccurrenceOn())
	if err != nil {
		return nil, err
	}
	var categoryName, channelName string
	categoryName, channelName, err = c.ruleLabels(ctx, item, dataValue.GetCategoryId(), dataValue.GetPaymentChannelId())
	if err != nil {
		return nil, err
	}
	item.Name = dataValue.GetName()
	item.Amount = dataValue.GetAmount()
	item.CategoryID = dataValue.GetCategoryId()
	item.PaymentChannelID = dataValue.GetPaymentChannelId()
	item.Frequency = int32(dataValue.GetFrequency())
	item.RuleText = dataValue.GetRuleText()
	item.NextOccurrenceOn = next
	item.Action = int32(dataValue.GetAction())
	item.UpdatedBy = authInfo.UserId
	item.UpdatedAt = timeNow()
	if err = c.repo.UpdateByID(ctx, item); err != nil {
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

// SetRuleStatus 启用或暂停固定支出规则。
func (c *LedgerFixedRuleCase) SetRuleStatus(ctx context.Context, req *appv1.SetLedgerFixedRuleStatusRequest) (*appv1.SetLedgerFixedRuleStatusResponse, error) {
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
		return nil, errorsx.PermissionDenied("只能修改自己的固定支出规则")
	}
	if req.GetEnabled() {
		item.Enabled = ledgerStatusActive
	} else {
		item.Enabled = ledgerStatusArchived
	}
	item.UpdatedBy = authInfo.UserId
	item.UpdatedAt = timeNow()
	if err = c.repo.UpdateByID(ctx, item); err != nil {
		return nil, err
	}
	return &appv1.SetLedgerFixedRuleStatusResponse{RuleId: item.ID, Enabled: item.Enabled == ledgerStatusActive}, nil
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

// ledgerFixedRuleItem 使用已加载的类目和渠道组装规则信息。
func ledgerFixedRuleItem(item *models.LedgerFixedRule, categoryName, channelName string) *appv1.LedgerFixedRuleItem {
	return &appv1.LedgerFixedRuleItem{Id: item.ID, Name: item.Name, Amount: item.Amount, CategoryId: item.CategoryID, CategoryName: categoryName, PaymentChannelId: item.PaymentChannelID, PaymentChannelName: channelName, Frequency: appv1.LedgerFixedRuleFrequency(item.Frequency), RuleText: item.RuleText, NextOccurrenceOn: formatLedgerDate(item.NextOccurrenceOn), Action: appv1.LedgerFixedRuleAction(item.Action), Enabled: item.Enabled == ledgerStatusActive}
}
