//go:build cgo

package app

import (
	"testing"

	"github.com/liujitcn/kratos-core/biz"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// TestLedgerCategoryMigration 验证按所选交易迁移、幂等重试及批次明细的一致性。
func TestLedgerCategoryMigration(t *testing.T) {
	// SQLite 只有 INTEGER 主键会自动生成 ID，业务模型的 BIGINT 标签保留给目标数据库。
	type testLedgerCategoryMigration struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerCategoryMigration
	}
	type testLedgerCategoryMigrationItem struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerCategoryMigrationItem
	}
	db, provider, ctx := newLedgerTestData(t, &models.LedgerCategory{}, &models.LedgerTransaction{}, &testLedgerCategoryMigration{}, &testLedgerCategoryMigrationItem{})
	var err error
	for i, name := range []string{"早餐", "餐饮"} {
		category := &models.LedgerCategory{ID: int64(i + 1), TenantID: 1, Name: name, OwnerType: ledgerOwnerTypeUser, Status: ledgerStatusActive, CreatedBy: 2, Direction: ledgerDirectionExpense}
		if err = db.Create(category).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i, owner := range []int64{2, 2, 3} {
		item := &models.LedgerTransaction{ID: int64(i + 1), TenantID: 1, CreatedBy: owner, CategoryID: 1, Amount: 100, AttachmentPaths: "[]"}
		if err = db.Create(item).Error; err != nil {
			t.Fatal(err)
		}
	}
	c := NewLedgerCategoryMigrationCase(&biz.BaseCase{}, provider, data.NewLedgerCategoryMigrationRepository(provider), data.NewLedgerCategoryMigrationItemRepository(provider), data.NewLedgerCategoryRepository(provider), data.NewLedgerTransactionRepository(provider))
	req := &appv1.CreateLedgerCategoryMigrationRequest{Migration: &appv1.LedgerCategoryMigrationData{
		SourceCategoryId: 1, TargetCategoryId: 2, RequestId: "one", TransactionIds: []int64{1, 3}, Mode: appv1.LedgerCategoryMigrationMode_LEDGER_CATEGORY_MIGRATION_MODE_SELECTED,
	}}
	var result *appv1.CreateLedgerCategoryMigrationResponse
	for range 2 {
		result, err = c.CreateMigration(ctx, req)
		if err != nil || result.TotalCount != 1 || result.SuccessCount != 1 {
			t.Fatalf("迁移结果错误 %v %v", result, err)
		}
	}
	var detail *appv1.GetLedgerCategoryMigrationResponse
	detail, err = c.GetMigration(ctx, &appv1.GetLedgerCategoryMigrationRequest{MigrationId: result.MigrationId})
	if err != nil || detail.SuccessCount != 1 || len(detail.Items) != 1 || detail.Items[0].TransactionId != 1 {
		t.Fatalf("迁移明细错误 %v %v", detail, err)
	}
	var items []models.LedgerTransaction
	if err = db.Find(&items).Error; err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if (item.ID == 1) != (item.CategoryID == 2) || item.Amount != 100 {
			t.Fatalf("交易迁移范围有误 %v", item)
		}
	}
}
