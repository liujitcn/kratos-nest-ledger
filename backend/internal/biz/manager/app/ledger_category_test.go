//go:build cgo

package app

import (
	"testing"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// TestDeleteCategory 验证只有本人的自定义类目可删除，同名重建后历史账目仍指向原类目。
func TestDeleteCategory(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerCategory{}, &models.LedgerTransaction{}, &models.LedgerFixedRule{})
	base := &biz.BaseCase{}
	categories := data.NewLedgerCategoryRepository(provider)
	c := NewLedgerCategoryCase(base, categories)
	err := db.Create(&[]models.LedgerCategory{
		{ID: 1, TenantID: 1, CreatedBy: 2, OwnerType: ledgerOwnerTypeUser, Direction: ledgerDirectionExpense, Name: "午餐", Icon: "food", Status: ledgerStatusActive},
		{ID: 2, TenantID: 1, CreatedBy: 2, OwnerType: ledgerOwnerTypeSystem, Name: "餐饮", Status: ledgerStatusActive},
		{ID: 3, TenantID: 1, CreatedBy: 3, OwnerType: ledgerOwnerTypeUser, Name: "早餐", Status: ledgerStatusActive},
		{ID: 4, TenantID: 2, CreatedBy: 2, OwnerType: ledgerOwnerTypeUser, Name: "晚餐", Status: ledgerStatusActive},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{2, 3, 4} {
		if err = c.DeleteCategory(ctx, id); err == nil {
			t.Fatalf("不能删除系统或其他用户、租户的类目 %d", id)
		}
	}
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	if err = db.Create(&models.LedgerTransaction{ID: 1, TenantID: 1, CreatedBy: 2, CategoryID: 1, CreatedAt: date}).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&models.LedgerFixedRule{ID: 1, TenantID: 1, UserID: 2, CategoryID: 1, Enabled: ledgerStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	if err = c.DeleteCategory(ctx, 1); err != nil {
		t.Fatal(err)
	}
	var deleted models.LedgerCategory
	if err = db.Unscoped().First(&deleted, 1).Error; err != nil || deleted.DeletedAt == 0 || deleted.Status != ledgerStatusActive {
		t.Fatalf("应只写入软删除时间 %v %v", deleted, err)
	}
	var list *appv1.ListLedgerCategoriesResponse
	list, err = c.ListCategories(ctx, &appv1.ListLedgerCategoriesRequest{})
	if err != nil || len(list.Items) != 1 || list.Items[0].Id != 2 || list.Items[0].Editable {
		t.Fatalf("只应保留只读系统类目 %v %v", list, err)
	}
	if err = db.Create(&models.LedgerCategory{ID: 5, TenantID: 1, CreatedBy: 2, OwnerType: ledgerOwnerTypeUser, Direction: ledgerDirectionExpense, Name: "午餐", Status: ledgerStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	bills := NewLedgerTransactionCase(base, provider, data.NewLedgerTransactionRepository(provider), categories, nil, nil, nil, nil)
	var history *appv1.ListLedgerTransactionsResponse
	history, err = bills.ListTransactions(ctx, &appv1.ListLedgerTransactionsRequest{Month: "2026-12", PageSize: 10})
	if err != nil || len(history.Items) != 1 || history.Items[0].CategoryId != 1 || history.Items[0].CategoryIcon != "food" {
		t.Fatalf("历史流水应保留原类目和图标 %v %v", history, err)
	}
	rules := NewLedgerFixedRuleCase(base, provider, data.NewLedgerFixedRuleRepository(provider), categories, nil)
	var rule *appv1.GetLedgerFixedRuleResponse
	rule, err = rules.GetRule(ctx, &appv1.GetLedgerFixedRuleRequest{RuleId: 1})
	if err != nil || rule.GetRule().GetCategoryName() != "午餐" {
		t.Fatalf("原规则应保留类目名称 %v %v", rule, err)
	}
	if _, err = rules.CreateRule(ctx, &appv1.CreateLedgerFixedRuleRequest{Rule: &appv1.LedgerFixedRuleData{Name: "工作餐", Amount: 123, CategoryId: 1, NextOccurrenceOn: "2026-12-01"}}); err == nil {
		t.Fatal("新规则不能使用已删除的类目")
	}
}
