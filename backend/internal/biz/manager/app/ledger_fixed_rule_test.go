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

// TestLedgerFixedRuleSchedule 验证创建和编辑统一拒绝非法调度值，并保留编辑时的暂停状态。
func TestLedgerFixedRuleSchedule(t *testing.T) {
	type testLedgerFixedRule struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerFixedRule
	}
	db, provider, ctx := newLedgerTestData(t, &testLedgerFixedRule{}, &models.LedgerCategory{})
	repo := data.NewLedgerFixedRuleRepository(provider)
	c := NewLedgerFixedRuleCase(&biz.BaseCase{}, provider, repo, data.NewLedgerCategoryRepository(provider), nil)
	err := db.Create(&models.LedgerCategory{ID: 10, TenantID: 1, Name: "住房", OwnerType: ledgerOwnerTypeSystem,
		Direction: ledgerDirectionExpense, Status: ledgerStatusActive}).Error
	if err != nil {
		t.Fatal(err)
	}
	form := &appv1.LedgerFixedRuleData{Name: "房租", Amount: 100, CategoryId: 10, RuleText: "每月",
		Frequency: appv1.LedgerFixedRuleFrequency(ledgerFixedMonthly), Action: appv1.LedgerFixedRuleAction(ledgerFixedConfirm), NextOccurrenceOn: "2026-01-31"}
	var created *appv1.CreateLedgerFixedRuleResponse
	created, err = c.CreateRule(ctx, &appv1.CreateLedgerFixedRuleRequest{Rule: form})
	if err != nil {
		t.Fatal(err)
	}
	id := created.Rule.Id
	if _, err = c.SetRuleStatus(ctx, &appv1.SetLedgerFixedRuleStatusRequest{RuleId: id}); err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]int32{{0, 1}, {5, 1}, {1, 0}, {1, 3}} {
		form.Frequency = appv1.LedgerFixedRuleFrequency(pair[0])
		form.Action = appv1.LedgerFixedRuleAction(pair[1])
		if _, err = c.CreateRule(ctx, &appv1.CreateLedgerFixedRuleRequest{Rule: form}); err == nil {
			t.Fatalf("创建时不应接受周期和动作 %v", pair)
		}
		if _, err = c.UpdateRule(ctx, &appv1.UpdateLedgerFixedRuleRequest{RuleId: id, Rule: form}); err == nil {
			t.Fatalf("更新时不应接受周期和动作 %v", pair)
		}
	}
	form.Frequency = appv1.LedgerFixedRuleFrequency(ledgerFixedWeekly)
	form.Action = appv1.LedgerFixedRuleAction(ledgerFixedAuto)
	form.RuleText = ""
	at := time.Date(2026, 2, 1, 0, 15, 0, 0, time.Local)
	form.NextOccurrenceOn = at.UTC().Format(time.RFC3339)
	if _, err = c.UpdateRule(ctx, &appv1.UpdateLedgerFixedRuleRequest{RuleId: id, Rule: form}); err != nil {
		t.Fatal(err)
	}
	var stored *models.LedgerFixedRule
	stored, err = repo.FindByID(ctx, id)
	if err != nil || stored.Enabled != ledgerStatusArchived || stored.RuleText != "" || stored.Frequency != ledgerFixedWeekly ||
		stored.Action != ledgerFixedAuto || !stored.NextOccurrenceOn.Equal(fixedRuleDate(at)) {
		t.Fatalf("更新规则失败 %+v %v", stored, err)
	}
}

// TestSetRuleStatus 验证恢复仅跳过暂停期，重复启用不吞掉正常积压，其他用户不能启停。
func TestSetRuleStatus(t *testing.T) {
	db, provider, scan := newLedgerFixedScanTest(t)
	ctx := engine.ContextWithAuthClaims(t.Context(), (&authdata.UserTokenPayload{TenantId: 1, UserId: 2}).MakeAuthClaims())
	c := NewLedgerFixedRuleCase(&biz.BaseCase{}, provider, data.NewLedgerFixedRuleRepository(provider), nil, nil)
	today := fixedRuleDate(timeNow())
	err := db.Create(&[]models.LedgerFixedRule{
		{ID: 1, TenantID: 1, UserID: 2, Amount: 100, Frequency: ledgerFixedWeekly, Action: ledgerFixedConfirm, Enabled: ledgerStatusArchived, NextOccurrenceOn: today.AddDate(0, 0, -14)},
		{ID: 2, TenantID: 1, UserID: 2, Amount: 200, Frequency: ledgerFixedWeekly, Action: ledgerFixedConfirm, Enabled: ledgerStatusArchived, NextOccurrenceOn: today.AddDate(0, 0, -9)},
		{ID: 3, TenantID: 1, UserID: 2, Amount: 300, Frequency: ledgerFixedDaily, Action: ledgerFixedConfirm, Enabled: ledgerStatusActive, NextOccurrenceOn: today.AddDate(0, 0, -1)},
	}).Error
	if err != nil {
		t.Fatal(err)
	}
	req := &appv1.SetLedgerFixedRuleStatusRequest{RuleId: 1, Enabled: true}
	for _, user := range []*authdata.UserTokenPayload{{TenantId: 1, UserId: 9}, {TenantId: 2, UserId: 2}} {
		if _, err = c.SetRuleStatus(engine.ContextWithAuthClaims(t.Context(), user.MakeAuthClaims()), req); err == nil {
			t.Fatal("不允许操作其他租户或用户的规则")
		}
	}
	for i, want := range []time.Time{today, today.AddDate(0, 0, 5), today.AddDate(0, 0, -1)} {
		req.RuleId = int64(i + 1)
		if _, err = c.SetRuleStatus(ctx, req); err != nil {
			t.Fatal(err)
		}
		var rule models.LedgerFixedRule
		if err = db.First(&rule, req.RuleId).Error; err != nil || !rule.NextOccurrenceOn.Equal(want) || rule.Enabled != ledgerStatusActive {
			t.Fatalf("恢复日期错误 %+v %v", rule, err)
		}
	}
	var count int
	count, err = scan.ScanDueRules(t.Context(), today)
	if err != nil || count != 3 {
		t.Fatalf("只应补齐正常积压和恢复当天的记录 %d %v", count, err)
	}
}

// TestDeleteRule 验证规则删除的权限、软删除标记和发生记录的处理范围。
func TestDeleteRule(t *testing.T) {
	db, provider, ctx := newLedgerTestData(t, &models.LedgerFixedRule{}, &models.LedgerFixedOccurrence{}, &models.LedgerTransaction{})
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
	occurrences := NewLedgerFixedOccurrenceCase(&biz.BaseCase{}, provider, data.NewLedgerFixedOccurrenceRepository(provider), rules, data.NewLedgerTransactionRepository(provider), nil)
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
