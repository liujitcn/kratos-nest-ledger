//go:build cgo

package app

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SQLite 只有 INTEGER 主键会自动生成 ID，业务模型的 BIGINT 标签保留给目标数据库。
type testLedgerFixedOccurrence struct {
	ID int64 `gorm:"primaryKey;autoIncrement"`
	models.LedgerFixedOccurrence
}

type testLedgerTransaction struct {
	ID int64 `gorm:"primaryKey;autoIncrement"`
	models.LedgerTransaction
}

type testLedgerTransactionHistory struct {
	ID int64 `gorm:"primaryKey;autoIncrement"`
	models.LedgerTransactionHistory
}

// TestLedgerFixedOccurrence 验证发生日期、分页、重复确认、跳过和交易历史的一致性。
func TestLedgerFixedOccurrence(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerFixedRule{}, &models.LedgerFixedOccurrence{}, &testLedgerTransaction{}, &testLedgerTransactionHistory{})
	rule := &models.LedgerFixedRule{ID: 1, TenantID: 1, UserID: 2, Name: "房租", Amount: 30000, CategoryID: 10}
	err := db.Create(rule).Error
	if err != nil {
		t.Fatal(err)
	}
	for i, key := range []string{"first", "second", "third"} {
		item := &models.LedgerFixedOccurrence{ID: int64(i + 1), TenantID: 1, UserID: 2, RuleID: rule.ID, Status: ledgerOccurrencePending, IdempotencyKey: key, OccurrenceOn: time.Date(2026, 12, i+1, 0, 0, 0, 0, time.Local)}
		if err = db.Create(item).Error; err != nil {
			t.Fatal(err)
		}
	}
	transactions := data.NewLedgerTransactionRepository(provider)
	history := data.NewLedgerTransactionHistoryRepository(provider)
	c := NewLedgerFixedOccurrenceCase(&biz.BaseCase{}, provider, data.NewLedgerFixedOccurrenceRepository(provider), data.NewLedgerFixedRuleRepository(provider), transactions, history)
	page := &appv1.ListLedgerFixedOccurrencesRequest{PageSize: 1, StartDate: "2026-12-01", EndDate: "2026-12-02"}
	var list *appv1.ListLedgerFixedOccurrencesResponse
	list, err = c.ListOccurrences(ctx, page)
	if err != nil || len(list.Items) != 1 || list.Items[0].Id != 2 || list.Items[0].RuleName != rule.Name || list.NextPageToken != "1" {
		t.Fatalf("首批发生记录错误 %v %v", list, err)
	}
	page.PageToken = list.NextPageToken
	list, err = c.ListOccurrences(ctx, page)
	if err != nil || len(list.Items) != 1 || list.Items[0].Id != 1 || list.NextPageToken != "" {
		t.Fatalf("末批发生记录错误 %v %v", list, err)
	}
	page.PageToken = "90"
	list, err = c.ListOccurrences(ctx, page)
	if err != nil || len(list.Items) != 0 || list.NextPageToken != "" {
		t.Fatalf("越界游标应返回空页 %v %v", list, err)
	}
	confirm := &appv1.ConfirmLedgerFixedOccurrenceRequest{OccurrenceId: 1, RequestId: "confirm-1"}
	foreign := engine.ContextWithAuthClaims(t.Context(), (&authdata.UserTokenPayload{TenantId: 9, UserId: 2}).MakeAuthClaims())
	if _, err = c.ConfirmOccurrence(foreign, confirm); err == nil {
		t.Fatal("其他租户不能确认该记录")
	}
	var wg sync.WaitGroup
	var results [2]*appv1.ConfirmLedgerFixedOccurrenceResponse
	var failures [2]error
	for i := range results {
		wg.Go(func() {
			results[i], failures[i] = c.ConfirmOccurrence(ctx, confirm)
		})
	}
	wg.Wait()
	if failures[0] != nil || failures[1] != nil || results[0].TransactionId == 0 || results[0].TransactionId != results[1].TransactionId || results[0].Amount != rule.Amount || results[1].Amount != rule.Amount {
		t.Fatalf("重复确认结果不同 %v %v", results, failures)
	}
	skip := &appv1.SkipLedgerFixedOccurrenceRequest{OccurrenceId: 1, RequestId: "skip-1"}
	if _, err = c.SkipOccurrence(ctx, skip); err == nil {
		t.Fatal("已确认记录不能跳过")
	}
	skip.OccurrenceId = 2
	skip.RequestId = "skip-2"
	for range 2 {
		if _, err = c.SkipOccurrence(ctx, skip); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = c.ConfirmOccurrence(ctx, &appv1.ConfirmLedgerFixedOccurrenceRequest{OccurrenceId: 2, RequestId: "confirm-2"}); err == nil {
		t.Fatal("已跳过记录不能确认")
	}
	var count int64
	if err = db.Model(&models.LedgerTransaction{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("应只产生一笔交易 %d %v", count, err)
	}
	histories := NewLedgerTransactionHistoryCase(&biz.BaseCase{}, history, transactions)
	req := &appv1.ListLedgerTransactionHistoriesRequest{TransactionId: results[0].TransactionId, PageSize: 1}
	var records *appv1.ListLedgerTransactionHistoriesResponse
	records, err = histories.ListHistories(ctx, req)
	if err != nil || len(records.Items) != 1 || records.Items[0].Action != 1 || records.NextPageToken != "" {
		t.Fatalf("创建快照错误 %v %v", records, err)
	}
	req.PageToken = "50"
	records, err = histories.ListHistories(ctx, req)
	if err != nil || len(records.Items) != 0 {
		t.Fatalf("历史越界游标应返回空页 %v %v", records, err)
	}
}

// TestScanDueRules 验证无登录扫描补齐漏跑日期、按归属入账，重复扫描与规则改价不改变历史。
func TestScanDueRules(t *testing.T) {
	db, provider, c := newLedgerFixedScanTest(t)
	today := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	now := today.Add(12 * time.Hour).UTC()
	rules := []models.LedgerFixedRule{
		{ID: 1, TenantID: 1, UserID: 2, Name: "餐费", Amount: 100, Frequency: ledgerFixedDaily, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: today.AddDate(0, 0, -2)},
		{ID: 2, TenantID: 1, UserID: 2, Name: "通勤", Amount: 2300, CategoryID: 10, PaymentChannelID: 11, Frequency: ledgerFixedWeekly, Action: ledgerFixedAuto, Enabled: ledgerStatusActive, NextOccurrenceOn: today.AddDate(0, 0, -7)},
		{ID: 3, TenantID: 9, UserID: 7, Name: "房租", Amount: 3500, CategoryID: 20, Frequency: ledgerFixedMonthly, Action: ledgerFixedAuto, Enabled: ledgerStatusActive, NextOccurrenceOn: today},
		{ID: 4, TenantID: 1, UserID: 3, Name: "年费", Amount: 500, Frequency: ledgerFixedYearly, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: today},
		{ID: 5, TenantID: 1, UserID: 2, Amount: 500, Frequency: ledgerFixedDaily, Action: ledgerFixedAuto, Enabled: ledgerStatusArchived, NextOccurrenceOn: today},
		{ID: 6, TenantID: 1, UserID: 2, Amount: 500, Frequency: ledgerFixedDaily, Action: ledgerFixedAuto, Enabled: ledgerStatusActive, NextOccurrenceOn: today.AddDate(0, 0, 1)},
		{ID: 7, TenantID: 1, UserID: 2, Amount: 500, Frequency: ledgerFixedDaily, Action: ledgerFixedAuto, Enabled: ledgerStatusActive, NextOccurrenceOn: today, DeletedAt: 1},
	}
	err := db.Create(&rules).Error
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var counts [2]int
	var failures [2]error
	for i := range counts {
		wg.Go(func() { counts[i], failures[i] = c.ScanDueRules(t.Context(), now) })
	}
	wg.Wait()
	if failures[0] != nil || failures[1] != nil || counts[0]+counts[1] != 7 {
		t.Fatalf("并发扫描应只新增七条记录 %v %v", counts, failures)
	}
	var occurrences []models.LedgerFixedOccurrence
	if err = db.Find(&occurrences).Error; err != nil || len(occurrences) != 7 {
		t.Fatalf("发生记录数错误 %v %v", occurrences, err)
	}
	for _, item := range occurrences {
		rule := rules[item.RuleID-1]
		if item.RuleID > 4 || item.UserID != rule.UserID || item.TenantID != rule.TenantID || item.IdempotencyKey == "" {
			t.Fatalf("发生记录范围或归属错误 %+v", item)
		}
		if rule.Action == ledgerFixedConfirm {
			if item.Status != ledgerOccurrencePending || item.TransactionID != 0 || item.ConfirmedAt != nil {
				t.Fatalf("提醒不应入账 %+v", item)
			}
			continue
		}
		var tx models.LedgerTransaction
		if err = db.First(&tx, item.TransactionID).Error; err != nil || item.Status != ledgerOccurrenceAuto || tx.TenantID != rule.TenantID ||
			tx.CreatedBy != rule.UserID || tx.UpdatedBy != rule.UserID || tx.Amount != rule.Amount || tx.Direction != ledgerDirectionExpense ||
			tx.CategoryID != rule.CategoryID || tx.PaymentChannelID != rule.PaymentChannelID || !tx.CreatedAt.Equal(item.OccurrenceOn) {
			t.Fatalf("自动入账不匹配 %+v %+v %v", item, tx, err)
		}
		var history models.LedgerTransactionHistory
		if err = db.Where(&models.LedgerTransactionHistory{TransactionID: tx.ID}).First(&history).Error; err != nil || history.Action != 1 ||
			history.ChangedBy != rule.UserID || history.TenantID != rule.TenantID || !history.ChangedAt.Equal(now) || history.AfterSnapshot == "" {
			t.Fatalf("创建历史错误 %+v %v", history, err)
		}
	}
	// 人为将到期日期回拨至已入账的日期，验证去重不依赖扫描游标。
	r := provider.Query(t.Context()).LedgerFixedRule
	_, err = r.WithContext(t.Context()).Where(r.ID.Eq(2)).UpdateSimple(r.NextOccurrenceOn.Value(rules[1].NextOccurrenceOn), r.Amount.Value(9000))
	if err != nil {
		t.Fatal(err)
	}
	var count int
	count, err = c.ScanDueRules(t.Context(), now)
	if err != nil || count != 0 {
		t.Fatalf("已存在的发生记录不应重复创建 %d %v", count, err)
	}
	var stored models.LedgerFixedRule
	if err = db.First(&stored, 2).Error; err != nil || !stored.NextOccurrenceOn.Equal(today.AddDate(0, 0, 7)) {
		t.Fatalf("回拨后应继续按周推进 %v %v", stored.NextOccurrenceOn, err)
	}
	for _, model := range []any{&models.LedgerTransaction{}, &models.LedgerTransactionHistory{}} {
		var rows int64
		if err = db.Model(model).Count(&rows).Error; err != nil || rows != 3 {
			t.Fatalf("%T 应仅有三条记录 %d %v", model, rows, err)
		}
	}
	ctx := engine.ContextWithAuthClaims(t.Context(), (&authdata.UserTokenPayload{TenantId: 1, UserId: 2}).MakeAuthClaims())
	var list *appv1.ListLedgerFixedOccurrencesResponse
	list, err = c.ListOccurrences(ctx, &appv1.ListLedgerFixedOccurrencesRequest{})
	if err != nil || len(list.Items) != 5 {
		t.Fatalf("只能查询本租户本人记录 %v %v", list, err)
	}
	for _, item := range list.Items {
		if item.RuleId == 2 && item.Amount != rules[1].Amount {
			t.Fatalf("规则改价后应展示真实账单金额 %v", item)
		}
		if item.Status == ledgerOccurrenceAuto {
			if _, err = c.ConfirmOccurrence(ctx, &appv1.ConfirmLedgerFixedOccurrenceRequest{OccurrenceId: item.Id}); err == nil {
				t.Fatal("自动入账后不能再次确认")
			}
			if _, err = c.SkipOccurrence(ctx, &appv1.SkipLedgerFixedOccurrenceRequest{OccurrenceId: item.Id}); err == nil {
				t.Fatal("自动入账后不能跳过")
			}
		}
	}
	t.Run("管理端仅查到本租户已自动入账的两笔原价流水", func(t *testing.T) {
		if err = db.Table("base_user").AutoMigrate(&testLedgerUser{}); err != nil {
			t.Fatal(err)
		}
		if err = db.AutoMigrate(&models.LedgerCategory{}, &models.LedgerPaymentChannel{}); err != nil {
			t.Fatal(err)
		}
		if err = db.Table("base_user").Create(&testLedgerUser{ID: 2, TenantID: 1, UserName: "owner"}).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Create(&models.LedgerCategory{ID: 10, TenantID: 1, Name: "交通"}).Error; err != nil {
			t.Fatal(err)
		}
		if err = db.Create(&models.LedgerPaymentChannel{ID: 11, TenantID: 1, Name: "现金"}).Error; err != nil {
			t.Fatal(err)
		}
		transactions := admin.NewLedgerTransactionCase(c.BaseCase, c.transactionRepo, data.NewLedgerCategoryRepository(provider), data.NewLedgerPaymentChannelRepository(provider))
		adminCtx := engine.ContextWithAuthClaims(t.Context(), (&authdata.UserTokenPayload{TenantId: 1, UserId: 8}).MakeAuthClaims())
		var page *adminv1.PageLedgerTransactionResponse
		page, err = transactions.PageLedgerTransaction(adminCtx, &adminv1.PageLedgerTransactionRequest{Month: "2026-12"})
		if err != nil || page.Total != 2 || len(page.Transactions) != 2 {
			t.Fatalf("管理端流水范围错误：%v，%v", page, err)
		}
		for _, tx := range page.Transactions {
			if tx.UserName != "owner" || tx.Amount != 2300 || tx.CategoryName != "交通" || tx.PaymentChannelName != "现金" {
				t.Fatalf("管理端固定支出信息错误：%v", tx)
			}
		}
	})
}

// TestScanDueRulesRollback 验证第二期发生记录写入失败时，整条规则及其流水、历史回滚，其他规则仍可提交。
func TestScanDueRulesRollback(t *testing.T) {
	db, _, c := newLedgerFixedScanTest(t)
	today := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	yesterday := today.AddDate(0, 0, -1)
	err := db.Create(&[]models.LedgerFixedRule{
		{ID: 1, TenantID: 1, UserID: 2, Amount: 300, Frequency: ledgerFixedDaily, Action: ledgerFixedAuto, Enabled: ledgerStatusActive, NextOccurrenceOn: yesterday},
		{ID: 2, TenantID: 1, UserID: 3, Amount: 400, Frequency: ledgerFixedDaily, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: today},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	// 使用错误归属的业务键触发唯一约束，不能将它误判为本规则已完成。
	conflict := &models.LedgerFixedOccurrence{TenantID: 1, RuleID: 3, UserID: 3, OccurrenceOn: today, IdempotencyKey: "fixed:1:2026-12-10"}
	if err = db.Create(conflict).Error; err != nil {
		t.Fatal(err)
	}
	var count int
	count, err = c.ScanDueRules(t.Context(), today)
	if err == nil || count != 1 {
		t.Fatalf("失败规则不应影响后续提醒 %d %v", count, err)
	}
	var rule models.LedgerFixedRule
	if err = db.First(&rule, 1).Error; err != nil || !rule.NextOccurrenceOn.Equal(yesterday) {
		t.Fatalf("失败规则不应推进 %v %v", rule.NextOccurrenceOn, err)
	}
	for _, model := range []any{&models.LedgerTransaction{}, &models.LedgerTransactionHistory{}, &models.LedgerFixedOccurrence{RuleID: 1}} {
		var rows int64
		if err = db.Model(model).Where(model).Count(&rows).Error; err != nil || rows != 0 {
			t.Fatalf("%T 未完整回滚 %d %v", model, rows, err)
		}
	}
	if err = db.Delete(conflict).Error; err != nil {
		t.Fatal(err)
	}
	count, err = c.ScanDueRules(t.Context(), today)
	if err != nil || count != 2 {
		t.Fatalf("修复后应重试两期 %d %v", count, err)
	}
}

// TestScanDueRulesBatch 验证整批坏规则不会饿死后续规则，单规则积压按上限分批消化。
func TestScanDueRulesBatch(t *testing.T) {
	db, _, c := newLedgerFixedScanTest(t)
	today := time.Date(2026, 12, 10, 0, 0, 0, 0, time.Local)
	rules := make([]models.LedgerFixedRule, fixedRuleBatchSize+1)
	for i := range rules {
		rules[i] = models.LedgerFixedRule{ID: int64(i + 1), TenantID: 1, UserID: 2, Amount: 100, Frequency: ledgerFixedDaily,
			Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: today.AddDate(0, 0, -fixedRuleCatchUpLimit)}
		if i < fixedRuleBatchSize {
			if i%2 == 0 {
				rules[i].Action = 99
			} else {
				rules[i].Frequency = 0
			}
		}
	}
	err := db.CreateInBatches(&rules, 20).Error
	if err != nil {
		t.Fatal(err)
	}
	var count int
	count, err = c.ScanDueRules(t.Context(), today)
	if err == nil || count != 0 {
		t.Fatalf("首批无效规则应报错且不生成 %d %v", count, err)
	}
	count, err = c.ScanDueRules(t.Context(), today)
	if err != nil || count != fixedRuleCatchUpLimit {
		t.Fatalf("后续规则未按上限补跑 %d %v", count, err)
	}
	if err = db.Delete(rules[:fixedRuleBatchSize]).Error; err != nil {
		t.Fatal(err)
	}
	count, err = c.ScanDueRules(t.Context(), today)
	if err != nil || count != 1 {
		t.Fatalf("未保留剩余一期 %d %v", count, err)
	}
}

// TestScanDueRulesCalendar 验证跨次扫描能找回短月和闰日截断前的原定日期。
func TestScanDueRulesCalendar(t *testing.T) {
	db, _, c := newLedgerFixedScanTest(t)
	start := time.Date(2024, 1, 31, 0, 0, 0, 0, time.Local)
	feb := time.Date(2024, 2, 29, 0, 0, 0, 0, time.Local)
	err := db.Create(&[]models.LedgerFixedRule{
		{ID: 1, TenantID: 1, UserID: 2, Amount: 100, Frequency: ledgerFixedMonthly, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: start},
		{ID: 2, TenantID: 1, UserID: 2, Amount: 100, Frequency: ledgerFixedMonthly, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: start.AddDate(0, 0, -1)},
		{ID: 3, TenantID: 1, UserID: 2, Amount: 100, Frequency: ledgerFixedYearly, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: feb},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	for _, day := range []time.Time{start, feb} {
		if _, err = c.ScanDueRules(t.Context(), day); err != nil {
			t.Fatal(err)
		}
	}
	for i, want := range []string{"2024-03-31", "2024-03-30", "2025-02-28"} {
		var rule models.LedgerFixedRule
		if err = db.First(&rule, i+1).Error; err != nil || formatLedgerDate(rule.NextOccurrenceOn) != want {
			t.Fatalf("规则 %d 预期 %s，得到 %v %v", i+1, want, rule.NextOccurrenceOn, err)
		}
	}
	for year := 2025; year <= 2027; year++ {
		if _, err = c.ScanDueRules(t.Context(), time.Date(year, 2, 28, 0, 0, 0, 0, time.Local)); err != nil {
			t.Fatal(err)
		}
	}
	var yearly models.LedgerFixedRule
	if err = db.First(&yearly, 3).Error; err != nil || formatLedgerDate(yearly.NextOccurrenceOn) != "2028-02-29" {
		t.Fatalf("闰年应恢复二十九日 %v %v", yearly.NextOccurrenceOn, err)
	}
}

// newLedgerFixedScanTest 为无登录的后台扫描准备隔离的发生记录、流水及历史表。
func newLedgerFixedScanTest(t *testing.T) (*gorm.DB, *data.Data, *LedgerFixedOccurrenceCase) {
	t.Helper()
	db, provider, _ := newLedgerTestData(t, &models.LedgerFixedRule{}, &testLedgerFixedOccurrence{}, &testLedgerTransaction{}, &testLedgerTransactionHistory{})
	c := NewLedgerFixedOccurrenceCase(&biz.BaseCase{}, provider, data.NewLedgerFixedOccurrenceRepository(provider), data.NewLedgerFixedRuleRepository(provider),
		data.NewLedgerTransactionRepository(provider), data.NewLedgerTransactionHistoryRepository(provider))
	return db, provider, c
}

// newLedgerTestData 为记账业务测试建立独立的内存数据库和登录上下文。
func newLedgerTestData(t *testing.T, tables ...any) (*gorm.DB, *data.Data, context.Context) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"))
	if err != nil {
		t.Fatal(err)
	}
	var pool *sql.DB
	pool, err = db.DB()
	if err != nil {
		t.Fatal(err)
	}
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if err = pool.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = db.AutoMigrate(tables...); err != nil {
		t.Fatal(err)
	}
	var provider *data.Data
	provider, err = data.NewData(map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}})
	if err != nil {
		t.Fatal(err)
	}
	claims := (&authdata.UserTokenPayload{TenantId: 1, UserId: 2, UserName: "owner"}).MakeAuthClaims()
	return db, provider, engine.ContextWithAuthClaims(t.Context(), claims)
}
