package app

import (
	"context"
	"maps"
	"slices"
	"sort"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// LedgerStatisticsCase 负责账单统计聚合查询。
type LedgerStatisticsCase struct {
	*biz.BaseCase
	transactionRepo *data.LedgerTransactionRepository
	categoryRepo    *data.LedgerCategoryRepository
	familyRepo      *data.LedgerFamilyRepository
	memberRepo      *data.LedgerFamilyMemberRepository
}

// NewLedgerStatisticsCase 创建账单统计聚合业务实例。
func NewLedgerStatisticsCase(baseCase *biz.BaseCase, transactionRepo *data.LedgerTransactionRepository, categoryRepo *data.LedgerCategoryRepository, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository) *LedgerStatisticsCase {
	return &LedgerStatisticsCase{BaseCase: baseCase, transactionRepo: transactionRepo, categoryRepo: categoryRepo, familyRepo: familyRepo, memberRepo: memberRepo}
}

// GetStatistics 按日期范围汇总可见账单，个人账额外提供每日收支、渠道和大额支出。
func (c *LedgerStatisticsCase) GetStatistics(ctx context.Context, req *appv1.GetLedgerStatisticsRequest) (*appv1.GetLedgerStatisticsResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var start, end time.Time
	start, end, err = parseLedgerDateRange(req.GetMonth(), req.GetStartDate(), req.GetEndDate())
	if err != nil {
		return nil, err
	}
	response := &appv1.GetLedgerStatisticsResponse{Scope: appv1.LedgerStatisticsScope_LEDGER_STATISTICS_SCOPE_PERSONAL, Month: start.Format("2006-01")}
	query := c.transactionRepo.Query(ctx).LedgerTransaction
	queryBuilder := query.WithContext(ctx).
		Select(query.ID, query.CreatedAt, query.CreatedBy, query.Direction, query.Amount, query.CategoryID, query.PaymentChannelID).
		Where(query.TenantID.Eq(authInfo.TenantId), query.CreatedAt.Gte(start), query.CreatedAt.Lt(end))
	family := req.GetScope() == appv1.LedgerStatisticsScope_LEDGER_STATISTICS_SCOPE_FAMILY
	memberByUser := make(map[int64]*models.LedgerFamilyMember)
	if family {
		response.Scope = req.GetScope()
		var members []*models.LedgerFamilyMember
		members, err = listCurrentLedgerFamilyMembers(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
		if err != nil {
			return nil, err
		}
		for _, member := range members {
			memberByUser[member.UserID] = member
		}
		queryBuilder = queryBuilder.Where(query.CreatedBy.In(slices.Collect(maps.Keys(memberByUser))...))
	} else {
		queryBuilder = queryBuilder.Where(query.CreatedBy.Eq(authInfo.UserId)).Order(query.Amount.Desc(), query.CreatedAt.Desc(), query.ID.Desc())
	}
	var items []*models.LedgerTransaction
	items, err = queryBuilder.Find()
	if err != nil {
		return nil, err
	}
	categoryTotals := make(map[int64]*appv1.LedgerStatisticsCategory)
	channelTotals := make(map[int64]*appv1.LedgerStatisticsChannel)
	daily := make(map[string]*appv1.LedgerStatisticsDaily)
	top := make([]*models.LedgerTransaction, 0, 5)
	for _, item := range items {
		if family {
			member := memberByUser[item.CreatedBy]
			if member == nil || !ledgerTransactionVisibleInFamily(item.CreatedAt, member) {
				continue
			}
		} else {
			date := formatLedgerDate(item.CreatedAt.Local())
			if daily[date] == nil {
				daily[date] = &appv1.LedgerStatisticsDaily{Date: date}
			}
			if item.Direction == ledgerDirectionIncome {
				daily[date].Income += item.Amount
			} else {
				daily[date].Expense += item.Amount
			}
		}
		if item.Direction == ledgerDirectionIncome {
			response.Income += item.Amount
			continue
		}
		response.Expense += item.Amount
		if categoryTotals[item.CategoryID] == nil {
			categoryTotals[item.CategoryID] = &appv1.LedgerStatisticsCategory{CategoryId: item.CategoryID}
		}
		categoryTotals[item.CategoryID].Amount += item.Amount
		categoryTotals[item.CategoryID].TransactionCount++
		if family {
			continue
		}
		if channelTotals[item.PaymentChannelID] == nil {
			channelTotals[item.PaymentChannelID] = &appv1.LedgerStatisticsChannel{PaymentChannelId: item.PaymentChannelID}
		}
		channelTotals[item.PaymentChannelID].Amount += item.Amount
		channelTotals[item.PaymentChannelID].TransactionCount++
		if len(top) < cap(top) {
			top = append(top, item)
		}
	}
	response.Balance = response.Income - response.Expense
	var categories map[int64]*models.LedgerCategory
	var channels map[int64]string
	categories, channels, err = ledgerTransactionLabels(ctx, c.categoryRepo.Query(ctx), authInfo.TenantId, slices.Collect(maps.Keys(categoryTotals)), slices.Collect(maps.Keys(channelTotals)))
	if err != nil {
		return nil, err
	}
	for _, date := range slices.Sorted(maps.Keys(daily)) {
		response.Daily = append(response.Daily, daily[date])
	}
	for _, item := range categoryTotals {
		category := categories[item.CategoryId]
		item.CategoryName = category.Name
		item.CategoryIcon = category.Icon
		if response.Expense > 0 {
			item.RatioBasisPoints = int32(item.Amount * 10000 / response.Expense)
		}
		response.Categories = append(response.Categories, item)
	}
	sort.Slice(response.Categories, func(i, j int) bool {
		a, b := response.Categories[i], response.Categories[j]
		if a.Amount == b.Amount {
			return a.CategoryId < b.CategoryId
		}
		return a.Amount > b.Amount
	})
	for _, item := range channelTotals {
		item.PaymentChannelName = channels[item.PaymentChannelId]
		response.Channels = append(response.Channels, item)
	}
	sort.Slice(response.Channels, func(i, j int) bool {
		a, b := response.Channels[i], response.Channels[j]
		if a.Amount == b.Amount {
			return a.PaymentChannelId < b.PaymentChannelId
		}
		return a.Amount > b.Amount
	})
	for _, item := range top {
		response.TopExpenses = append(response.TopExpenses, &appv1.LedgerStatisticsTopExpense{
			Id: item.ID, CategoryId: item.CategoryID, CategoryName: categories[item.CategoryID].Name,
			OccurredAt: formatLedgerTime(item.CreatedAt), Amount: item.Amount, PaymentChannelName: channels[item.PaymentChannelID],
		})
	}
	return response, nil
}
