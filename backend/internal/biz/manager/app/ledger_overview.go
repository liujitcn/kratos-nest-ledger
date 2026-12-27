package app

import (
	"context"
	"errors"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gorm"
)

// LedgerOverviewCase 负责账单首页聚合查询。
type LedgerOverviewCase struct {
	*biz.BaseCase
	transactionRepo *data.LedgerTransactionRepository
	categoryRepo    *data.LedgerCategoryRepository
	budgetRepo      *data.LedgerBudgetRepository
	familyRepo      *data.LedgerFamilyRepository
	memberRepo      *data.LedgerFamilyMemberRepository
}

// NewLedgerOverviewCase 创建账单首页聚合业务实例。
func NewLedgerOverviewCase(baseCase *biz.BaseCase, transactionRepo *data.LedgerTransactionRepository, categoryRepo *data.LedgerCategoryRepository, budgetRepo *data.LedgerBudgetRepository, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository) *LedgerOverviewCase {
	return &LedgerOverviewCase{BaseCase: baseCase, transactionRepo: transactionRepo, categoryRepo: categoryRepo, budgetRepo: budgetRepo, familyRepo: familyRepo, memberRepo: memberRepo}
}

// GetOverview 查询个人账单首页的月度聚合信息。
func (c *LedgerOverviewCase) GetOverview(ctx context.Context, req *appv1.GetLedgerOverviewRequest) (*appv1.GetLedgerOverviewResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var start, end time.Time
	start, end, err = parseLedgerMonth(req.GetMonth())
	if err != nil {
		return nil, err
	}
	query := c.transactionRepo.Query(ctx).LedgerTransaction
	queryBuilder := query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.CreatedAt.Gte(start), query.CreatedAt.Lt(end))
	memberByUser := map[int64]*models.LedgerFamilyMember{}
	if req.GetScope() == appv1.LedgerOverviewScope_LEDGER_OVERVIEW_SCOPE_FAMILY {
		var members []*models.LedgerFamilyMember
		members, err = listCurrentLedgerFamilyMembers(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
		if err != nil {
			return nil, err
		}
		memberIDs := make([]int64, 0, len(members))
		for _, member := range members {
			memberIDs = append(memberIDs, member.UserID)
			memberByUser[member.UserID] = member
		}
		queryBuilder = queryBuilder.Where(query.CreatedBy.In(memberIDs...))
	} else {
		queryBuilder = queryBuilder.Where(query.CreatedBy.Eq(authInfo.UserId))
	}
	var items []*models.LedgerTransaction
	items, err = queryBuilder.Order(query.CreatedAt.Desc(), query.ID.Desc()).Find()
	if err != nil {
		return nil, err
	}
	responseScope := appv1.LedgerOverviewScope_LEDGER_OVERVIEW_SCOPE_PERSONAL
	if req.GetScope() == appv1.LedgerOverviewScope_LEDGER_OVERVIEW_SCOPE_FAMILY {
		responseScope = appv1.LedgerOverviewScope_LEDGER_OVERVIEW_SCOPE_FAMILY
	}
	response := &appv1.GetLedgerOverviewResponse{Scope: responseScope, Month: start.Format("2006-01")}
	recent := make([]*models.LedgerTransaction, 0, 20)
	categoryIDs := make([]int64, 0, 20)
	for _, item := range items {
		if len(memberByUser) > 0 {
			member := memberByUser[item.CreatedBy]
			if member == nil || !ledgerTransactionVisibleInFamily(item.CreatedAt, member) {
				continue
			}
		}
		if len(recent) < 20 {
			recent = append(recent, item)
			categoryIDs = append(categoryIDs, item.CategoryID)
		}
		if item.Direction == ledgerDirectionIncome {
			response.Income += item.Amount
		} else {
			response.Expense += item.Amount
		}
	}
	response.Balance = response.Income - response.Expense
	budgetQuery := c.budgetRepo.Query(ctx).LedgerBudget
	var budget *models.LedgerBudget
	budget, err = budgetQuery.WithContext(ctx).Where(budgetQuery.TenantID.Eq(authInfo.TenantId), budgetQuery.ScopeType.Eq(ledgerScopePersonal), budgetQuery.ScopeID.Eq(authInfo.UserId), budgetQuery.BudgetMonth.Eq(start)).First()
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err == nil {
		response.Budget = budget.Amount
		response.BudgetUsed = response.Expense
		response.BudgetRemaining = budget.Amount - response.Expense
		if response.BudgetRemaining < 0 {
			response.BudgetRemaining = 0
		}
		daysRemaining := int64(time.Until(end).Hours()/24) + 1
		if daysRemaining < 1 {
			daysRemaining = 1
		}
		response.DailyAvailable = response.BudgetRemaining / daysRemaining
	}
	var categories map[int64]*models.LedgerCategory
	categories, _, err = ledgerTransactionLabels(ctx, c.categoryRepo.Query(ctx), authInfo.TenantId, categoryIDs, nil)
	if err != nil {
		return nil, err
	}
	var ownerNames map[int64]string
	ownerNames, err = ledgerOwnerNames(ctx, c.memberRepo, recent, authInfo.UserId, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	for _, item := range recent {
		category := categories[item.CategoryID]
		editable := item.CreatedBy == authInfo.UserId
		response.Entries = append(response.Entries, &appv1.LedgerOverviewEntry{Id: item.ID, Direction: item.Direction, CategoryName: category.Name, CategoryIcon: category.Icon, Amount: item.Amount, OccurredAt: formatLedgerTime(item.CreatedAt), OwnerName: ownerNames[item.CreatedBy], Editable: editable, HasAttachment: len(decodeLedgerAttachments(item.AttachmentPaths)) > 0})
	}
	return response, nil
}
