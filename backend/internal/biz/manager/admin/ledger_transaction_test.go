//go:build cgo

package admin

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// TestLedgerTransactionConsumer 验证列表和详情的归属人、附件以及租户内的组合筛选和分页。
func TestLedgerTransactionConsumer(t *testing.T) {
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
	if err = db.AutoMigrate(&models.LedgerTransaction{}, &models.LedgerCategory{}); err != nil {
		t.Fatal(err)
	}
	type testUser struct {
		ID        int64
		TenantID  int64
		UserName  string
		DeletedAt int64
	}
	if err = db.Table("base_user").AutoMigrate(&testUser{}); err != nil {
		t.Fatal(err)
	}
	if err = db.Table("base_user").Create(&[]testUser{
		{ID: 1, TenantID: 1, UserName: "owner"},
		{ID: 2, TenantID: 1, UserName: "editor"},
		{ID: 3, TenantID: 2, UserName: "foreign"},
		{ID: 4, TenantID: 1, UserName: "deleted", DeletedAt: 1},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&models.LedgerCategory{ID: 10, TenantID: 1, Name: "餐饮"}).Error; err != nil {
		t.Fatal(err)
	}
	occurredAt := time.Date(2026, 12, 15, 12, 30, 0, 0, time.Local)
	ownerIDs := []int64{1, 2, 3, 4, 5, 1}
	for i, userID := range ownerIDs {
		item := &models.LedgerTransaction{
			ID: int64(i + 1), TenantID: 1, CategoryID: 10, CreatedBy: userID, UpdatedBy: 2,
			CreatedAt: occurredAt, AttachmentPaths: `["receipt.jpg","invoice.png"]`,
		}
		if err = db.Create(item).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err = db.Create(&models.LedgerCategory{ID: 11, TenantID: 2, Name: "餐饮"}).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&models.LedgerTransaction{ID: 7, TenantID: 2, CategoryID: 11, CreatedBy: 3, CreatedAt: occurredAt, AttachmentPaths: "[]"}).Error; err != nil {
		t.Fatal(err)
	}
	clients := map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}}
	var provider *data.Data
	provider, err = data.NewData(clients)
	if err != nil {
		t.Fatal(err)
	}
	transactions := NewLedgerTransactionCase(
		&biz.BaseCase{GormClients: clients},
		data.NewLedgerTransactionRepository(provider),
		data.NewLedgerCategoryRepository(provider),
		data.NewLedgerPaymentChannelRepository(provider),
	)
	claims := (&authdata.UserTokenPayload{TenantId: 1, UserId: 2, UserName: "editor"}).MakeAuthClaims()
	ctx := engine.ContextWithAuthClaims(t.Context(), claims)
	userQueries := 0
	if err = db.Callback().Query().Before("gorm:query").Register("test:count_users", func(tx *gorm.DB) {
		if tx.Statement.Table == "base_user" {
			userQueries++
		}
	}); err != nil {
		t.Fatal(err)
	}
	var page *adminv1.PageLedgerTransactionResponse
	page, err = transactions.PageLedgerTransaction(ctx, &adminv1.PageLedgerTransactionRequest{Month: "2026-12", PageNum: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 6 || len(page.Transactions) != 6 || userQueries != 1 {
		t.Fatalf("流水数量或批量查询次数不符，用户查询 %d 次，流水 %v", userQueries, page)
	}
	names := map[int64]string{1: "owner", 2: "editor"}
	for _, item := range page.Transactions {
		if item.TenantId != 1 || item.UserName != names[item.CreatedBy] || item.CreatedBy != ownerIDs[item.Id-1] {
			t.Fatalf("列表归属人不符：%v", item)
		}
		var detail *adminv1.LedgerTransaction
		detail, err = transactions.GetLedgerTransaction(ctx, item.Id)
		if err != nil {
			t.Fatal(err)
		}
		if detail.CreatedBy != item.CreatedBy || detail.UserName != item.UserName || detail.CreatedAt != item.CreatedAt {
			t.Fatalf("详情和列表不一致：%v，%v", detail, item)
		}
		if !slices.Equal(item.AttachmentPaths, []string{"receipt.jpg", "invoice.png"}) || !slices.Equal(detail.AttachmentPaths, item.AttachmentPaths) {
			t.Fatalf("多附件内容或顺序不符：%v，%v", item.AttachmentPaths, detail.AttachmentPaths)
		}
	}
	if _, err = transactions.GetLedgerTransaction(ctx, 7); err == nil {
		t.Fatal("不应读取其他租户的交易")
	}
	start := time.Date(2026, 11, 30, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 12, 2, 0, 0, 0, 0, time.Local)
	for i, at := range []time.Time{start.Add(-time.Second), start, end.Add(-time.Second), end} {
		item := &models.LedgerTransaction{ID: int64(i + 8), TenantID: 1, CategoryID: 10, CreatedBy: 1, CreatedAt: at, AttachmentPaths: "[]"}
		if err = db.Create(item).Error; err != nil {
			t.Fatal(err)
		}
	}
	filter := &adminv1.PageLedgerTransactionRequest{
		Month: "2026-12", CreatedAt: []string{"2026-11-30", "2026-12-01"}, UserName: "wne", PageSize: 1,
	}
	for i, id := range []int64{10, 9} {
		filter.PageNum = int64(i + 1)
		page, err = transactions.PageLedgerTransaction(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 2 || len(page.Transactions) != 1 || page.Transactions[0].Id != id || page.Transactions[0].UserName != "owner" {
			t.Fatalf("跨月日期及用户名筛选结果不符：%v", page)
		}
	}
	filter.PageNum = 1
	filter.CreatedAt = []string{"2026-12-15", "2026-12-15"}
	for _, name := range []string{"deleted", "foreign", "1"} {
		filter.UserName = name
		page, err = transactions.PageLedgerTransaction(ctx, filter)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != 0 || len(page.Transactions) != 0 {
			t.Fatalf("用户名 %q 不应匹配交易：%v", name, page)
		}
	}
}

// TestParseAdminLedgerRange 验证不完整、错误或倒序的日期不会退回默认月份。
func TestParseAdminLedgerRange(t *testing.T) {
	for _, dates := range [][]string{{"2026-12-01"}, {"2026-02-29", "2026-03-01"}, {"2026-12-01", "invalid"}, {"2026-12-02", "2026-12-01"}} {
		if _, _, err := parseAdminLedgerRange("", dates); err == nil {
			t.Fatalf("应拒绝无效的交易日期范围：%v", dates)
		}
	}
}
