package app

import (
	"context"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

const (
	ledgerScopePersonal int32 = 1
	ledgerScopeFamily   int32 = 2
)

// LedgerBudgetCase 负责月度预算业务。
type LedgerBudgetCase struct {
	*biz.BaseCase
	budgetRepo      *data.LedgerBudgetRepository
	transactionRepo *data.LedgerTransactionRepository
}

// NewLedgerBudgetCase 创建月度预算业务实例。
func NewLedgerBudgetCase(baseCase *biz.BaseCase, budgetRepo *data.LedgerBudgetRepository, transactionRepo *data.LedgerTransactionRepository) *LedgerBudgetCase {
	return &LedgerBudgetCase{BaseCase: baseCase, budgetRepo: budgetRepo, transactionRepo: transactionRepo}
}

// GetBudget 查询当前用户的月度预算。
func (c *LedgerBudgetCase) GetBudget(ctx context.Context, req *appv1.GetLedgerBudgetRequest) (*appv1.GetLedgerBudgetResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	if req.GetScope() == appv1.LedgerBudgetScope_LEDGER_BUDGET_SCOPE_FAMILY {
		return nil, errorsx.InvalidArgument("家庭预算暂未配置")
	}
	start, end, err := parseLedgerMonth(req.GetMonth())
	if err != nil {
		return nil, err
	}
	query := c.budgetRepo.Query(ctx).LedgerBudget
	budget, budgetErr := query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.ScopeType.Eq(ledgerScopePersonal), query.ScopeID.Eq(authInfo.UserId), query.BudgetMonth.Eq(start)).First()
	used, err := c.usedAmount(ctx, authInfo.TenantId, authInfo.UserId, start, end)
	if err != nil {
		return nil, err
	}
	response := &appv1.GetLedgerBudgetResponse{Scope: appv1.LedgerBudgetScope_LEDGER_BUDGET_SCOPE_PERSONAL, Month: start.Format("2006-01"), Used: used, Configured: budgetErr == nil}
	if budgetErr == nil {
		response.Amount = budget.Amount
		response.Remaining = max(0, budget.Amount-used)
		response.DailyAvailable = response.Remaining / int64(max(1, int(end.Sub(start).Hours()/24)))
	}
	return response, nil
}

// UpsertBudget 保存当前用户的月度预算。
func (c *LedgerBudgetCase) UpsertBudget(ctx context.Context, req *appv1.UpsertLedgerBudgetRequest) (*appv1.UpsertLedgerBudgetResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	dataValue := req.GetBudget()
	if dataValue == nil || dataValue.GetScope() == appv1.LedgerBudgetScope_LEDGER_BUDGET_SCOPE_FAMILY {
		return nil, errorsx.InvalidArgument("仅支持个人预算")
	}
	if dataValue.GetAmount() <= 0 {
		return nil, errorsx.InvalidArgument("预算金额必须大于 0")
	}
	start, end, err := parseLedgerMonth(dataValue.GetMonth())
	if err != nil {
		return nil, err
	}
	query := c.budgetRepo.Query(ctx).LedgerBudget
	budget, findErr := query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.ScopeType.Eq(ledgerScopePersonal), query.ScopeID.Eq(authInfo.UserId), query.BudgetMonth.Eq(start)).First()
	if findErr != nil {
		budget = &models.LedgerBudget{TenantID: authInfo.TenantId, ScopeType: ledgerScopePersonal, ScopeID: authInfo.UserId, BudgetMonth: start, CreatedBy: authInfo.UserId, CreatedAt: timeNow()}
	}
	budget.Amount = dataValue.GetAmount()
	budget.UpdatedBy = authInfo.UserId
	budget.UpdatedAt = timeNow()
	if budget.ID == 0 {
		if err = c.budgetRepo.Create(ctx, budget); err != nil {
			return nil, err
		}
	} else if err = c.budgetRepo.UpdateByID(ctx, budget); err != nil {
		return nil, err
	}
	used, err := c.usedAmount(ctx, authInfo.TenantId, authInfo.UserId, start, end)
	if err != nil {
		return nil, err
	}
	return &appv1.UpsertLedgerBudgetResponse{Scope: appv1.LedgerBudgetScope_LEDGER_BUDGET_SCOPE_PERSONAL, Month: start.Format("2006-01"), Amount: budget.Amount, Used: used, Remaining: max(0, budget.Amount-used)}, nil
}

// usedAmount 统计个人账单月度支出。
func (c *LedgerBudgetCase) usedAmount(ctx context.Context, tenantID int64, userID int64, start, end time.Time) (int64, error) {
	query := c.transactionRepo.Query(ctx).LedgerTransaction
	items, err := query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.CreatedBy.Eq(userID), query.Direction.Eq(ledgerDirectionExpense), query.CreatedAt.Gte(start), query.CreatedAt.Lt(end)).Find()
	if err != nil {
		return 0, err
	}
	var result int64
	for _, item := range items {
		result += item.Amount
	}
	return result, nil
}

// parseLedgerMonth 解析月份并返回月份起止时间。
func parseLedgerMonth(value string) (time.Time, time.Time, error) {
	if value == "" {
		value = time.Now().Format("2006-01")
	}
	start, err := time.ParseInLocation("2006-01", value, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("月份格式无效")
	}
	return start, start.AddDate(0, 1, 0), nil
}
