//go:build cgo

package app

import (
	"testing"

	"github.com/liujitcn/kratos-core/biz"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// TestDeletePaymentChannel 验证渠道软删除的权限、可选范围和账目展示。
func TestDeletePaymentChannel(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerPaymentChannel{}, &models.LedgerCategory{}, &models.LedgerTransaction{})
	base := &biz.BaseCase{}
	channels := data.NewLedgerPaymentChannelRepository(provider)
	c := NewLedgerPaymentChannelCase(base, channels)
	err := db.Create(&[]models.LedgerPaymentChannel{
		{ID: 1, TenantID: 1, CreatedBy: 2, OwnerType: ledgerOwnerTypeUser, Name: "饭卡", Status: ledgerStatusActive},
		{ID: 2, TenantID: 1, CreatedBy: 2, OwnerType: ledgerOwnerTypeSystem, Name: "现金", Status: ledgerStatusActive},
		{ID: 3, TenantID: 1, CreatedBy: 3, OwnerType: ledgerOwnerTypeUser, Name: "饭卡", Status: ledgerStatusActive},
		{ID: 4, TenantID: 2, CreatedBy: 2, OwnerType: ledgerOwnerTypeUser, Name: "饭卡", Status: ledgerStatusActive},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{2, 3, 4} {
		if err = c.DeletePaymentChannel(ctx, id); err == nil {
			t.Fatalf("不能删除系统或其他用户、租户的渠道 %d", id)
		}
	}
	if err = db.Create(&models.LedgerCategory{ID: 2, TenantID: 1, Name: "餐饮", OwnerType: ledgerOwnerTypeSystem, Direction: ledgerDirectionExpense, Status: ledgerStatusActive}).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&models.LedgerTransaction{ID: 1, TenantID: 1, CreatedBy: 2, CategoryID: 2, PaymentChannelID: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err = c.DeletePaymentChannel(ctx, 1); err != nil {
		t.Fatal(err)
	}
	var deleted models.LedgerPaymentChannel
	if err = db.Unscoped().First(&deleted, 1).Error; err != nil || deleted.DeletedAt == 0 || deleted.Status != ledgerStatusActive {
		t.Fatalf("应只写入软删除时间 %v %v", deleted, err)
	}
	var list *appv1.ListLedgerPaymentChannelsResponse
	list, err = c.ListPaymentChannels(ctx, &appv1.ListLedgerPaymentChannelsRequest{})
	if err != nil || len(list.Items) != 1 || list.Items[0].Id != 2 || list.Items[0].Editable {
		t.Fatalf("只应保留只读系统渠道 %v %v", list, err)
	}
	bills := NewLedgerTransactionCase(base, provider, data.NewLedgerTransactionRepository(provider), data.NewLedgerCategoryRepository(provider), channels, nil, nil, nil)
	var detail *appv1.GetLedgerTransactionResponse
	detail, err = bills.GetTransaction(ctx, &appv1.GetLedgerTransactionRequest{TransactionId: 1})
	if err != nil || detail.PaymentChannelName != "饭卡" {
		t.Fatalf("历史账目应保留支付渠道名称 %v %v", detail, err)
	}
	if err = bills.validateReferences(ctx, 2, 1, 1, 2, ledgerDirectionExpense); err == nil {
		t.Fatal("新账目不能引用已删除的渠道")
	}
}
