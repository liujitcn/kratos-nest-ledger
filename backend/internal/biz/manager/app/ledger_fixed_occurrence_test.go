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
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestLedgerFixedOccurrence 验证发生日期、分页、重复确认、跳过和交易历史的一致性。
func TestLedgerFixedOccurrence(t *testing.T) {
	// SQLite 只有 INTEGER 主键会自动生成 ID，业务模型的 BIGINT 标签保留给目标数据库。
	type testLedgerTransaction struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerTransaction
	}
	type testLedgerTransactionHistory struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerTransactionHistory
	}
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
