//go:build cgo

package app

import (
	"database/sql"
	"testing"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestLedgerStatistics 验证跨月收支、支出排行、分类分页和家庭成员的可见范围。
func TestLedgerStatistics(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"))
	if err != nil {
		t.Fatal(err)
	}
	var pool *sql.DB
	pool, err = db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err = pool.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = db.AutoMigrate(&models.LedgerTransaction{}, &models.LedgerCategory{}, &models.LedgerPaymentChannel{}, &models.LedgerFamily{}, &models.LedgerFamilyMember{}); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2024, 2, 29, 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 0, 3)
	last := end.Add(-time.Second)
	visible := start.AddDate(0, 0, 1)
	for _, rows := range []any{
		&[]models.LedgerCategory{{ID: 10, TenantID: 1, Name: "餐饮", Icon: "food"}, {ID: 20, TenantID: 1, Name: "出行"}},
		&[]models.LedgerPaymentChannel{{ID: 11, TenantID: 1, Name: "现金"}, {ID: 22, TenantID: 1, Name: "银行卡"}},
		&models.LedgerFamily{ID: 1, TenantID: 1, Status: ledgerStatusActive},
		&[]models.LedgerFamilyMember{
			{ID: 1, TenantID: 1, FamilyID: 1, UserID: 1, OccupiedUserID: 1, Status: ledgerStatusActive},
			{ID: 2, TenantID: 1, FamilyID: 1, UserID: 2, OccupiedUserID: 2, Status: ledgerStatusActive, VisibleFrom: &visible},
		},
		&[]models.LedgerTransaction{
			{ID: 1, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, CategoryID: 10, Amount: 100},
			{ID: 2, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, CategoryID: 10, PaymentChannelID: 11, Amount: 200},
			{ID: 3, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, CategoryID: 10, PaymentChannelID: 11, Amount: 300},
			{ID: 4, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, CategoryID: 10, PaymentChannelID: 11, Amount: 400},
			{ID: 5, TenantID: 1, CreatedBy: 1, CreatedAt: last, Direction: ledgerDirectionExpense, CategoryID: 20, PaymentChannelID: 22, Amount: 500},
			{ID: 6, TenantID: 1, CreatedBy: 1, CreatedAt: last, Direction: ledgerDirectionExpense, CategoryID: 20, PaymentChannelID: 22, Amount: 600},
			{ID: 7, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionIncome, CategoryID: 30, PaymentChannelID: 11, Amount: 4000},
			{ID: 8, TenantID: 2, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, Amount: 7000},
			{ID: 9, TenantID: 1, CreatedBy: 2, CreatedAt: start, Direction: ledgerDirectionExpense, Amount: 7000},
			{ID: 10, TenantID: 1, CreatedBy: 2, CreatedAt: last, Direction: ledgerDirectionExpense, CategoryID: 20, Amount: 99},
			{ID: 11, TenantID: 1, CreatedBy: 1, CreatedAt: end, Direction: ledgerDirectionExpense, Amount: 7000},
			{ID: 12, TenantID: 1, CreatedBy: 1, CreatedAt: start.Add(-time.Second), Direction: ledgerDirectionIncome, Amount: 100},
			{ID: 13, TenantID: 1, CreatedBy: 1, CreatedAt: start, Direction: ledgerDirectionExpense, Amount: 7000, DeletedAt: 1},
		},
	} {
		if err = db.Create(rows).Error; err != nil {
			t.Fatal(err)
		}
	}
	clients := map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}}
	var provider *data.Data
	provider, err = data.NewData(clients)
	if err != nil {
		t.Fatal(err)
	}
	base := &biz.BaseCase{GormClients: clients}
	transactions := data.NewLedgerTransactionRepository(provider)
	categories := data.NewLedgerCategoryRepository(provider)
	families, members := data.NewLedgerFamilyRepository(provider), data.NewLedgerFamilyMemberRepository(provider)
	stats := NewLedgerStatisticsCase(base, transactions, categories, families, members)
	bills := NewLedgerTransactionCase(base, provider, transactions, categories, data.NewLedgerPaymentChannelRepository(provider), data.NewLedgerTransactionHistoryRepository(provider), families, members)
	claims := (&authdata.UserTokenPayload{TenantId: 1, UserId: 1, UserName: "owner"}).MakeAuthClaims()
	ctx := engine.ContextWithAuthClaims(t.Context(), claims)
	queries := 0
	if err = db.Callback().Query().Before("gorm:query").Register("test:count", func(*gorm.DB) { queries++ }); err != nil {
		t.Fatal(err)
	}
	req := &appv1.GetLedgerStatisticsRequest{Month: "2024-02", StartDate: "2024-02-29", EndDate: "2024-03-02"}
	var result *appv1.GetLedgerStatisticsResponse
	result, err = stats.GetStatistics(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if queries > 3 || result.Expense != 2100 || result.Income != 4000 || result.Balance != 1900 {
		t.Fatalf("汇总或查询次数异常：%d，%v", queries, result)
	}
	if len(result.Daily) != 2 || result.Daily[0].Date != req.StartDate || result.Daily[0].Income != 4000 || result.Daily[0].Expense != 1000 || result.Daily[1].Date != req.EndDate || result.Daily[1].Expense != 1100 {
		t.Fatalf("每日收支异常：%v", result.Daily)
	}
	if len(result.Categories) != 2 || result.Categories[0].CategoryName != "出行" || result.Categories[1].TransactionCount != 4 || result.Categories[1].RatioBasisPoints != 4761 {
		t.Fatalf("类目统计异常：%v", result.Categories)
	}
	if len(result.Channels) != 3 || result.Channels[0].PaymentChannelName != "银行卡" || result.Channels[1].Amount != 900 || result.Channels[1].TransactionCount != 3 || result.Channels[2].PaymentChannelId != 0 {
		t.Fatalf("渠道统计异常：%v", result.Channels)
	}
	if len(result.TopExpenses) != 5 || result.TopExpenses[0].Id != 6 || result.TopExpenses[4].Id != 2 || result.TopExpenses[0].CategoryName != "出行" || result.TopExpenses[0].PaymentChannelName != "银行卡" || result.TopExpenses[0].OccurredAt != formatLedgerTime(last) {
		t.Fatalf("大额支出异常：%v", result.TopExpenses)
	}
	pageReq := &appv1.ListLedgerTransactionsRequest{StartDate: req.StartDate, EndDate: req.EndDate, Direction: appv1.LedgerTransactionDirection_LEDGER_TRANSACTION_DIRECTION_EXPENSE, CategoryId: 10, PageSize: 2}
	for _, firstID := range []int64{4, 2} {
		queries = 0
		var page *appv1.ListLedgerTransactionsResponse
		page, err = bills.ListTransactions(ctx, pageReq)
		if err != nil || queries > 4 || page.Total != 4 || len(page.Items) != 2 || page.Items[0].Id != firstID || page.Items[0].CategoryIcon != "food" || page.Items[0].PaymentChannelName != "现金" {
			t.Fatalf("分类下钻异常：%v，%v，查询 %d 次", page, err, queries)
		}
		pageReq.PageToken = page.NextPageToken
	}
	if pageReq.PageToken != "" {
		t.Fatal("最后一页仍有游标")
	}
	req.Scope = appv1.LedgerStatisticsScope_LEDGER_STATISTICS_SCOPE_FAMILY
	result, err = stats.GetStatistics(ctx, req)
	if err != nil || result.Expense != 2199 || len(result.Daily)+len(result.Channels)+len(result.TopExpenses) != 0 {
		t.Fatalf("家庭可见范围异常：%v，%v", result, err)
	}
	result, err = stats.GetStatistics(ctx, &appv1.GetLedgerStatisticsRequest{Month: "2024-02"})
	if err != nil || result.Expense != 1000 || result.Income != 4100 || result.Month != "2024-02" {
		t.Fatalf("原月份查询异常：%v，%v", result, err)
	}
}
