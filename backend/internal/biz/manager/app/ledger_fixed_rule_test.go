//go:build cgo

package app

import (
	"testing"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
)

// TestDeleteRule 验证规则删除的权限、软删除标记和发生记录的处理范围。
func TestDeleteRule(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerFixedRule{}, &models.LedgerFixedOccurrence{})
	rules := data.NewLedgerFixedRuleRepository(provider)
	c := NewLedgerFixedRuleCase(&biz.BaseCase{}, provider, rules, nil, nil)
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	rule := &models.LedgerFixedRule{ID: 1, TenantID: 1, UserID: 2, Name: "房租", Amount: 12300, Enabled: ledgerStatusActive}
	err := db.Create(rule).Error
	if err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&[]models.LedgerFixedOccurrence{
		{ID: 1, TenantID: 1, UserID: 2, RuleID: 1, Status: ledgerOccurrenceConfirm, TransactionID: 8, OccurrenceOn: day, IdempotencyKey: "booked"},
		{ID: 2, TenantID: 1, UserID: 2, RuleID: 1, Status: ledgerOccurrencePending, OccurrenceOn: day.AddDate(0, 0, 1), IdempotencyKey: "pending"},
	}).Error; err != nil {
		t.Fatal(err)
	}
	for _, user := range []*authdata.UserTokenPayload{{TenantId: 2, UserId: 2}, {TenantId: 1, UserId: 3}} {
		if err = c.DeleteRule(engine.ContextWithAuthClaims(t.Context(), user.MakeAuthClaims()), rule.ID); err == nil {
			t.Fatal("不能删除其他租户或用户的固定支出规则")
		}
	}
	if err = c.DeleteRule(ctx, rule.ID); err != nil {
		t.Fatal(err)
	}
	var deleted models.LedgerFixedRule
	if err = db.Unscoped().First(&deleted, rule.ID).Error; err != nil || deleted.DeletedAt == 0 || deleted.Enabled != rule.Enabled {
		t.Fatalf("规则应保留原启用状态并写入删除时间 %v %v", deleted, err)
	}
	var list *appv1.ListLedgerFixedRulesResponse
	list, err = c.ListRules(ctx, &appv1.ListLedgerFixedRulesRequest{IncludeDisabled: true})
	if err != nil || len(list.Items) != 0 {
		t.Fatalf("包含已暂停规则时也不能返回已删除项 %v %v", list, err)
	}
	occurrences := NewLedgerFixedOccurrenceCase(&biz.BaseCase{}, provider, data.NewLedgerFixedOccurrenceRepository(provider), rules, nil, nil)
	var records *appv1.ListLedgerFixedOccurrencesResponse
	records, err = occurrences.ListOccurrences(ctx, &appv1.ListLedgerFixedOccurrencesRequest{PageSize: 10})
	if err != nil || len(records.Items) != 2 {
		t.Fatalf("删除后应能查看全部生成记录 %v %v", records, err)
	}
	pending, booked := records.Items[0], records.Items[1]
	if pending.Status != ledgerOccurrenceSkipped || booked.Status != ledgerOccurrenceConfirm || booked.TransactionId != 8 || booked.RuleName != rule.Name || booked.Amount != rule.Amount {
		t.Fatalf("只应跳过待确认项，保留已入账记录 %v", records)
	}
	if _, err = occurrences.ConfirmOccurrence(ctx, &appv1.ConfirmLedgerFixedOccurrenceRequest{OccurrenceId: pending.Id}); err == nil {
		t.Fatal("删除后不可再确认已跳过的发生记录")
	}
}

// TestDeleteRuleRollback 验证更新发生记录失败时撤销规则删除。
func TestDeleteRuleRollback(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerFixedRule{})
	rules := data.NewLedgerFixedRuleRepository(provider)
	c := NewLedgerFixedRuleCase(&biz.BaseCase{}, provider, rules, nil, nil)
	err := db.Create(&models.LedgerFixedRule{ID: 1, TenantID: 1, UserID: 2, Enabled: ledgerStatusArchived}).Error
	if err != nil {
		t.Fatal(err)
	}
	// 故意缺少发生记录表，让事务中的第二条写入失败。
	if err = c.DeleteRule(ctx, 1); err == nil {
		t.Fatal("更新发生记录失败时不能返回成功")
	}
	if _, err = rules.FindByID(ctx, 1); err != nil {
		t.Fatalf("删除失败后应保留已暂停的规则 %v", err)
	}
}
