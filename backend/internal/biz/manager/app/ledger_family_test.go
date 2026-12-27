package app

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v3/errors"
	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/liujitcn/kratos-core/biz"
	configv1 "github.com/liujitcn/kratos-kit/api/gen/go/config/v1"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	"github.com/liujitcn/kratos-kit/database/gorm/driver"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// TestLedgerFamilyQR 验证动态邀请、申请审批及家庭成员关系的完整生命周期。
func TestLedgerFamilyQR(t *testing.T) {
	db := openFamilyTestDB(t)
	t.Run("重复打开、刷新、租户隔离与并发抢码", func(t *testing.T) {
		f := newFamilyTest(t, db)
		old := f.qr(f.owner, false)
		if f.qr(f.owner, false) != old {
			t.Fatal("重复打开应复用有效码")
		}
		token := f.qr(f.owner, true)
		if token == old {
			t.Fatal("刷新后仍返回旧码")
		}
		f.denied(f.family.PreviewFamily(f.user, &appv1.PreviewFamilyRequest{Token: old}))
		f.denied(f.members.ApplyFamily(f.user, &appv1.ApplyFamilyRequest{Token: old}))
		f.denied(f.family.PreviewFamily(f.foreign, &appv1.PreviewFamilyRequest{Token: token}))
		f.denied(f.members.ApplyFamily(f.foreign, &appv1.ApplyFamilyRequest{Token: token}))
		preview, err := f.family.PreviewFamily(f.user, &appv1.PreviewFamilyRequest{Token: token})
		if err != nil || preview.GetName() != "测试家庭" || preview.GetOwnerName() != "创建者" {
			t.Fatalf("家庭预览异常：%v，%v", preview, err)
		}

		start := make(chan struct{})
		var wg sync.WaitGroup
		var results [2]error
		for i, ctx := range []context.Context{f.user, f.other} {
			wg.Go(func() {
				<-start
				_, results[i] = f.members.ApplyFamily(ctx, &appv1.ApplyFamilyRequest{Token: token})
			})
		}
		close(start)
		wg.Wait()
		if results[0] != nil {
			results[0], results[1] = results[1], results[0]
		}
		f.ok(nil, results[0])
		f.denied(nil, results[1])
		if list := f.list(f.owner); len(list.Applications) != 1 || len(list.Items) != 1 {
			t.Fatalf("同一码应只产生一条待审申请：%v", list)
		}
	})

	t.Run("归档家庭不能发码、预览、申请或审批", func(t *testing.T) {
		f := newFamilyTest(t, db)
		pending := f.apply(f.user)
		token := f.qr(f.owner, false)
		f.ok(nil, db.Model(&models.LedgerFamily{ID: f.familyID}).Update("status", ledgerStatusArchived).Error)
		f.denied(f.family.GetInviteQr(f.owner, &appv1.GetInviteQrRequest{}))
		f.denied(f.family.PreviewFamily(f.other, &appv1.PreviewFamilyRequest{Token: token}))
		f.denied(f.members.ApplyFamily(f.other, &appv1.ApplyFamilyRequest{Token: token}))
		f.denied(f.members.ReviewApplication(f.owner, pending))
	})

	t.Run("撤回重申、审批权限、退出与移除后重新加入", func(t *testing.T) {
		f := newFamilyTest(t, db)
		used := f.qr(f.owner, false)
		first := f.apply(f.user)
		list := f.list(f.owner)
		if len(list.Items) != 1 || !list.Items[0].IsCurrentUser || len(list.Applications) != 1 ||
			list.Applications[0].Id != first.MemberId || list.Applications[0].ApplicationVersion != first.ApplicationVersion {
			t.Fatalf("待审申请应与正式成员分开：%v", list)
		}
		if list.Items[0].DisplayName != "创建者" || list.Applications[0].DisplayName != "申请人" {
			t.Fatalf("家庭成员和待审申请应显示昵称：%v", list)
		}
		f.denied(f.members.ListMembers(f.user, &appv1.ListLedgerFamilyMembersRequest{}))
		withdraw := &appv1.WithdrawApplicationRequest{MemberId: first.MemberId, ApplicationVersion: first.ApplicationVersion}
		f.denied(f.members.WithdrawApplication(f.other, withdraw))
		f.denied(f.members.ReviewApplication(f.user, first))
		f.ok(f.members.WithdrawApplication(f.user, withdraw))
		f.denied(f.members.ApplyFamily(f.user, &appv1.ApplyFamilyRequest{Token: used}))
		current := f.apply(f.user)
		if current.MemberId != first.MemberId || current.ApplicationVersion <= first.ApplicationVersion {
			t.Fatalf("重新申请未更新原关系版本：%v → %v", first, current)
		}
		f.denied(f.members.ReviewApplication(f.owner, first))
		f.denied(f.members.WithdrawApplication(f.user, withdraw))
		f.ok(f.members.ReviewApplication(f.owner, current))
		f.denied(f.members.ReviewApplication(f.owner, current))
		f.denied(f.family.GetInviteQr(f.user, &appv1.GetInviteQrRequest{}))
		f.denied(f.members.LeaveFamily(f.owner, &appv1.LeaveLedgerFamilyRequest{}))
		f.denied(f.members.RemoveMember(f.user, &appv1.RemoveMemberRequest{MemberId: list.Items[0].Id}))
		pending := f.apply(f.other)
		if visible := f.list(f.user); len(visible.Items) != 2 || len(visible.Applications) != 0 {
			t.Fatalf("普通成员不应看到待审申请：%v", visible)
		}
		f.denied(f.members.ReviewApplication(f.user, pending))
		pending.Approve = false
		f.ok(f.members.ReviewApplication(f.owner, pending))
		f.checkFamily(f.other, 0)

		f.checkFamily(f.user, f.familyID)
		f.ok(f.members.LeaveFamily(f.user, &appv1.LeaveLedgerFamilyRequest{}))
		f.checkFamily(f.user, 0)
		current = f.apply(f.user)
		f.ok(f.members.ReviewApplication(f.owner, current))
		f.checkFamily(f.user, f.familyID)
		f.ok(f.members.RemoveMember(f.owner, &appv1.RemoveMemberRequest{MemberId: current.MemberId}))
		f.checkFamily(f.user, 0)
		f.ok(f.members.ReviewApplication(f.owner, f.apply(f.user)))
		f.checkFamily(f.user, f.familyID)
	})

	t.Run("动态码和申请过期、一人一家", func(t *testing.T) {
		f := newFamilyTest(t, db)
		f.qr(f.owner, false)
		family := &models.LedgerFamily{ID: f.familyID}
		f.ok(nil, db.Model(family).Update("invite_expires_at", time.Now().Add(-time.Minute)).Error)
		// 截止时间参与签名，按数据库实际精度重签，避免因签名不匹配而误判过期校验通过。
		f.ok(nil, db.First(family).Error)
		token := familyInviteToken(family)
		f.denied(f.family.PreviewFamily(f.user, &appv1.PreviewFamilyRequest{Token: token}))
		f.denied(f.members.ApplyFamily(f.user, &appv1.ApplyFamilyRequest{Token: token}))
		create := &appv1.CreateLedgerFamilyRequest{Family: &appv1.LedgerFamilyData{Name: "另一家庭"}}
		f.ok(f.family.CreateFamily(f.other, create))
		pending := f.apply(f.user)
		f.denied(f.members.ReviewApplication(f.other, pending))
		f.denied(f.family.CreateFamily(f.user, create))
		f.denied(f.members.ApplyFamily(f.user, &appv1.ApplyFamilyRequest{Token: f.qr(f.other, false)}))
		cutoff := time.Now().Add(-24 * time.Hour)
		member := &models.LedgerFamilyMember{ID: pending.MemberId}
		f.ok(nil, db.Model(member).Update("applied_at", cutoff.Add(time.Minute)).Error)
		if len(f.list(f.owner).Applications) != 1 {
			t.Fatal("未满 24 小时的申请提前失效")
		}
		f.ok(nil, db.Model(member).Update("applied_at", cutoff.Add(-time.Minute)).Error)
		f.denied(f.members.ReviewApplication(f.owner, pending))
		f.checkFamily(f.user, 0)
		if len(f.list(f.owner).Applications) != 0 {
			t.Fatal("过期申请仍在待审列表中")
		}
		f.ok(f.members.ReviewApplication(f.owner, f.apply(f.user)))
		f.denied(f.family.CreateFamily(f.user, create))
		f.denied(f.members.ApplyFamily(f.user, &appv1.ApplyFamilyRequest{Token: f.qr(f.other, true)}))
		f.checkFamily(f.user, f.familyID)
	})
}

// TestLedgerFamilyManagement 验证当前家庭定位、改名、成员管理和解散后的共享边界。
func TestLedgerFamilyManagement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"))
	if err != nil {
		if strings.Contains(err.Error(), "CGO_ENABLED=0") {
			t.Skip("SQLite 集成测试需要 CGO")
		}
		t.Fatal(err)
	}
	// SQLite 自增主键必须声明为 INTEGER，其他列沿用真实业务模型。
	type testFamily struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerFamily
	}
	type testMember struct {
		ID int64 `gorm:"primaryKey;autoIncrement"`
		models.LedgerFamilyMember
	}
	prepareFamilyTestDB(t, db, &testFamily{}, &testMember{}, &models.LedgerCategory{}, &models.LedgerTransaction{})
	t.Run("历史创建者关系仍标为有效时只允许修改当前家庭", func(t *testing.T) {
		f := newFamilyTest(t, db)
		var oldMember models.LedgerFamilyMember
		f.ok(nil, db.Where(&models.LedgerFamilyMember{FamilyID: f.familyID}).First(&oldMember).Error)
		// 模拟旧关系已释放用户占位，但状态仍为有效的历史数据。
		f.ok(nil, db.Model(&oldMember).Update("occupied_user_id", nil).Error)
		f.ok(f.family.CreateFamily(f.owner, &appv1.CreateLedgerFamilyRequest{Family: &appv1.LedgerFamilyData{Name: "我的"}}))
		var current *appv1.GetLedgerFamilyResponse
		current, err = f.family.GetFamily(f.owner, &appv1.GetLedgerFamilyRequest{})
		if err != nil || current.Name != "我的" || current.FamilyId == f.familyID {
			t.Fatalf("未选中当前家庭：%v，%v", current, err)
		}
		rename := &appv1.RenameLedgerFamilyRequest{FamilyId: current.FamilyId, Family: &appv1.LedgerFamilyData{Name: "周末之家"}}
		f.ok(f.family.RenameFamily(f.owner, rename))
		rename.FamilyId = f.familyID
		f.denied(f.family.RenameFamily(f.owner, rename))
		var state *appv1.GetLedgerFamilyResponse
		state, err = f.family.GetFamily(f.owner, &appv1.GetLedgerFamilyRequest{})
		if err != nil || state.FamilyId != current.FamilyId || state.Name != rename.Family.Name {
			t.Fatalf("当前家庭改名后回读错误：%v，%v", state, err)
		}
		if list := f.list(f.owner); len(list.Items) != 1 || list.Items[0].Id == oldMember.ID || !list.Items[0].IsCurrentUser {
			t.Fatalf("成员列表未使用当前家庭：%v", list)
		}
		var old models.LedgerFamily
		f.ok(nil, db.First(&old, f.familyID).Error)
		if old.Name != "测试家庭" {
			t.Fatalf("历史家庭被改名：%s", old.Name)
		}
	})

	f := newFamilyTest(t, db)
	member := f.apply(f.user)
	list := f.list(f.owner)
	if len(list.Items) != 1 || list.Items[0].DisplayName != "创建者" || len(list.Applications) != 1 || list.Applications[0].DisplayName != "申请人" {
		t.Fatalf("家庭成员和待审申请应显示昵称：%v", list)
	}
	f.ok(f.members.ReviewApplication(f.owner, member))
	pending := f.apply(f.other)
	list = f.list(f.owner)
	if len(list.Applications) != 1 || list.Applications[0].DisplayName != "" {
		t.Fatalf("未设置昵称时显示名应留空，不能暴露账号：%v", list.Applications)
	}
	token := f.qr(f.owner, false)
	rename := &appv1.RenameLedgerFamilyRequest{FamilyId: f.familyID, Family: &appv1.LedgerFamilyData{Name: "周末之家"}}
	dissolve := &appv1.DissolveLedgerFamilyRequest{FamilyId: f.familyID}
	for _, ctx := range []context.Context{f.user, f.other, f.foreign} {
		f.denied(f.family.RenameFamily(ctx, rename))
		f.denied(f.family.DissolveFamily(ctx, dissolve))
	}
	f.denied(f.family.RenameFamily(f.owner, &appv1.RenameLedgerFamilyRequest{FamilyId: f.familyID, Family: &appv1.LedgerFamilyData{Name: "  "}}))
	f.ok(f.family.RenameFamily(f.owner, rename))
	var state *appv1.GetLedgerFamilyResponse
	state, err = f.family.GetFamily(f.user, &appv1.GetLedgerFamilyRequest{})
	if err != nil || state.Name != rename.Family.Name || state.MemberCount != 2 {
		t.Fatalf("改名后家庭信息错误：%v，%v", state, err)
	}
	adminFamilies := admin.NewLedgerFamilyCase(f.family.BaseCase, f.family.familyRepo, f.family.memberRepo)
	var detail *adminv1.LedgerFamily
	detail, err = adminFamilies.GetLedgerFamily(f.owner, f.familyID)
	if err != nil || detail.Name != state.Name || detail.MemberCount != 2 || detail.Status != commonv1.LedgerFamilyStatus_LEDGER_FAMILY_STATUS_ACTIVE {
		t.Fatalf("改名后管理端与移动端家庭信息不一致：%v，%v", detail, err)
	}
	f.denied(adminFamilies.GetLedgerFamily(f.foreign, f.familyID))
	var relation models.LedgerFamilyMember
	f.ok(nil, db.First(&relation, member.MemberId).Error)
	f.ok(nil, db.Create(&models.LedgerCategory{ID: 10, TenantID: relation.TenantID, Name: "餐饮"}).Error)
	date := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	f.ok(nil, db.Create(&models.LedgerTransaction{ID: 50, CategoryID: 10, TenantID: relation.TenantID, CreatedBy: relation.UserID, Amount: 1299, CreatedAt: date}).Error)
	bills := NewLedgerTransactionCase(
		f.family.BaseCase, f.provider, data.NewLedgerTransactionRepository(f.provider), data.NewLedgerCategoryRepository(f.provider),
		data.NewLedgerPaymentChannelRepository(f.provider), data.NewLedgerTransactionHistoryRepository(f.provider), f.family.familyRepo, f.family.memberRepo,
	)
	req := &appv1.ListLedgerTransactionsRequest{Month: "2026-12", Scope: appv1.LedgerTransactionScope_LEDGER_TRANSACTION_SCOPE_FAMILY}
	var page *appv1.ListLedgerTransactionsResponse
	page, err = bills.ListTransactions(f.owner, req)
	if err != nil || len(page.Items) != 1 || page.Items[0].FamilyMemberId != member.MemberId || page.Items[0].Editable {
		t.Fatalf("家庭流水归属或编辑权限错误：%v，%v", page, err)
	}
	if page.Items[0].OwnerName != "申请人" {
		t.Fatalf("家庭流水应显示归属人昵称而不是固定文案：%q", page.Items[0].OwnerName)
	}
	f.ok(f.family.DissolveFamily(f.owner, dissolve))
	detail, err = adminFamilies.GetLedgerFamily(f.owner, f.familyID)
	if err != nil || detail.Status != commonv1.LedgerFamilyStatus_LEDGER_FAMILY_STATUS_ARCHIVED || detail.MemberCount != 0 {
		t.Fatalf("解散后管理端应显示已归档且无有效成员：%v，%v", detail, err)
	}
	var archived models.LedgerFamily
	f.ok(nil, db.First(&archived, f.familyID).Error)
	if archived.Status != ledgerStatusArchived || archived.InviteExpiresAt != nil {
		t.Fatal("解散后应归档家庭并清空邀请有效期")
	}
	for _, ctx := range []context.Context{f.owner, f.user, f.other} {
		f.checkFamily(ctx, 0)
		f.denied(bills.ListTransactions(ctx, req))
	}
	f.denied(f.family.PreviewFamily(f.other, &appv1.PreviewFamilyRequest{Token: token}))
	f.denied(f.members.ReviewApplication(f.owner, pending))
	f.denied(bills.GetTransaction(f.owner, &appv1.GetLedgerTransactionRequest{TransactionId: 50}))
	req.Scope = appv1.LedgerTransactionScope_LEDGER_TRANSACTION_SCOPE_PERSONAL
	page, err = bills.ListTransactions(f.user, req)
	if err != nil || len(page.Items) != 1 || page.Items[0].FamilyMemberId != 0 || !page.Items[0].Editable || page.Items[0].Amount != 1299 {
		t.Fatalf("解散后未保留完整的个人流水：%v，%v", page, err)
	}
	if page.Items[0].OwnerName != "" {
		t.Fatalf("本人流水不应附带归属人文案：%q", page.Items[0].OwnerName)
	}
	for _, ctx := range []context.Context{f.owner, f.user, f.other} {
		f.ok(f.family.CreateFamily(ctx, &appv1.CreateLedgerFamilyRequest{Family: &appv1.LedgerFamilyData{Name: "新家庭"}}))
	}
	f.denied(f.family.RenameFamily(f.owner, rename))
	f.denied(f.family.DissolveFamily(f.owner, dissolve))
}

type familyTest struct {
	*testing.T
	provider                    *data.Data
	family                      *LedgerFamilyCase
	members                     *LedgerFamilyMemberCase
	familyID                    int64
	tenantID, ownerID           int64
	owner, user, other, foreign context.Context
}

// TestLedgerFamilyDataScope 验证"仅本人"数据范围的移动端默认角色在真实隔离回调下完成家庭共享，且租户隔离和归属校验保持有效。
func TestLedgerFamilyDataScope(t *testing.T) {
	db := openFamilyScopeTestDB(t)
	f := newFamilyTestWithDataScope(t, db, kitgorm.DataScopeSelfUser)
	token := f.qr(f.owner, false)
	preview, err := f.family.PreviewFamily(f.user, &appv1.PreviewFamilyRequest{Token: token})
	if err != nil || preview.GetName() != "测试家庭" || preview.GetOwnerName() != "创建者" {
		t.Fatalf("仅本人范围的用户应能预览邀请家庭：%v，%v", preview, err)
	}
	f.denied(f.family.PreviewFamily(f.foreign, &appv1.PreviewFamilyRequest{Token: token}))
	f.denied(f.members.ApplyFamily(f.foreign, &appv1.ApplyFamilyRequest{Token: token}))
	pending := f.apply(f.user)
	if list := f.list(f.owner); len(list.Items) != 1 || len(list.Applications) != 1 || list.Applications[0].Id != pending.MemberId {
		t.Fatalf("创建者应看到其他用户的待审申请：%v", list)
	}
	f.denied(f.members.ListMembers(f.user, &appv1.ListLedgerFamilyMembersRequest{}))
	f.ok(f.members.ReviewApplication(f.owner, pending))
	f.checkFamily(f.user, f.familyID)
	f.denied(f.members.ListMembers(f.other, &appv1.ListLedgerFamilyMembersRequest{}))
	if list := f.list(f.user); len(list.Items) != 2 || len(list.Applications) != 0 {
		t.Fatalf("普通成员应看到全部正式成员：%v", list)
	}

	categories := NewLedgerCategoryCase(f.family.BaseCase, data.NewLedgerCategoryRepository(f.provider))
	f.ok(nil, db.Create(&models.LedgerCategory{ID: 10, TenantID: f.tenantID, CreatedBy: 1, OwnerType: ledgerOwnerTypeSystem, Direction: ledgerDirectionExpense, Name: "餐饮", Status: ledgerStatusActive}).Error)
	f.ok(nil, db.Create(&models.LedgerCategory{ID: 11, TenantID: f.tenantID, CreatedBy: f.ownerID, OwnerType: ledgerOwnerTypeUser, Direction: ledgerDirectionExpense, Name: "宠物", Status: ledgerStatusActive}).Error)
	var categoryList *appv1.ListLedgerCategoriesResponse
	categoryList, err = categories.ListCategories(f.user, &appv1.ListLedgerCategoriesRequest{})
	if err != nil || len(categoryList.Items) != 1 || categoryList.Items[0].Id != 10 || categoryList.Items[0].Editable {
		t.Fatalf("仅本人范围的用户应看到系统类目且看不到他人类目：%v，%v", categoryList, err)
	}
	f.denied(categories.UpdateCategory(f.user, &appv1.UpdateLedgerCategoryRequest{CategoryId: 11}))

	bills := NewLedgerTransactionCase(
		f.family.BaseCase, f.provider, data.NewLedgerTransactionRepository(f.provider), data.NewLedgerCategoryRepository(f.provider),
		data.NewLedgerPaymentChannelRepository(f.provider), data.NewLedgerTransactionHistoryRepository(f.provider), f.family.familyRepo, f.family.memberRepo,
	)
	var created *appv1.CreateLedgerTransactionResponse
	created, err = bills.CreateTransaction(f.owner, &appv1.CreateLedgerTransactionRequest{Transaction: &appv1.LedgerTransactionData{
		Direction: appv1.LedgerTransactionDirection_LEDGER_TRANSACTION_DIRECTION_EXPENSE, CategoryId: 10, Amount: 1299, OccurredAt: "2026-12-01",
	}})
	if err != nil || created.GetTransaction().GetCategoryName() != "餐饮" {
		t.Fatalf("仅本人范围的用户应能使用系统类目记账：%v，%v", created, err)
	}
	req := &appv1.ListLedgerTransactionsRequest{Month: "2026-12", Scope: appv1.LedgerTransactionScope_LEDGER_TRANSACTION_SCOPE_FAMILY}
	var page *appv1.ListLedgerTransactionsResponse
	page, err = bills.ListTransactions(f.user, req)
	if err != nil || len(page.Items) != 1 || page.Items[0].FamilyMemberId == 0 || page.Items[0].Editable || page.Items[0].CategoryName != "餐饮" {
		t.Fatalf("家庭成员应看到创建者的流水：%v，%v", page, err)
	}
	f.denied(bills.GetTransaction(f.other, &appv1.GetLedgerTransactionRequest{TransactionId: created.GetTransaction().GetId()}))
	f.ok(f.members.RemoveMember(f.owner, &appv1.RemoveMemberRequest{MemberId: pending.MemberId}))
	f.checkFamily(f.user, 0)
	f.denied(bills.GetTransaction(f.user, &appv1.GetLedgerTransactionRequest{TransactionId: created.GetTransaction().GetId()}))
	f.denied(bills.ListTransactions(f.user, req))
	f.ok(f.family.DissolveFamily(f.owner, &appv1.DissolveLedgerFamilyRequest{FamilyId: f.familyID}))
	var active int64
	f.ok(nil, db.Model(&models.LedgerFamilyMember{}).Where("family_id = ? AND status = ?", f.familyID, memberActive).Count(&active).Error)
	if active != 0 {
		t.Fatalf("解散后仍残留 %d 名有效成员", active)
	}
}

// newFamilyTest 为每个场景分配独立租户和用户，通过实际仓储创建家庭。
func newFamilyTest(t *testing.T, db *gorm.DB) *familyTest {
	t.Helper()
	return newFamilyTestWithDataScope(t, db, kitgorm.DataScopeUnknown)
}

// newFamilyTestWithDataScope 按指定角色数据范围签发用户身份，复现移动端默认角色的访问路径。
func newFamilyTestWithDataScope(t *testing.T, db *gorm.DB, dataScope int32) *familyTest {
	t.Helper()
	clients := map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}}
	provider, err := data.NewData(clients)
	if err != nil {
		t.Fatal(err)
	}
	base := &biz.BaseCase{GormClients: clients}
	families, members := data.NewLedgerFamilyRepository(provider), data.NewLedgerFamilyMemberRepository(provider)
	f := &familyTest{
		T:        t,
		provider: provider,
		family:   NewLedgerFamilyCase(base, provider, families, members),
		members:  NewLedgerFamilyMemberCase(base, provider, families, members),
	}
	tenantID := time.Now().UnixMicro()
	f.tenantID, f.ownerID = tenantID, tenantID+1
	user := func(tenant, id int64, userName, nickName string) context.Context {
		if err = db.Table("base_user").Create(map[string]any{"id": id, "tenant_id": tenant, "user_name": userName, "nick_name": nickName}).Error; err != nil {
			t.Fatal(err)
		}
		claims := (&authdata.UserTokenPayload{TenantId: tenant, UserId: id, UserName: userName, DataScope: dataScope}).MakeAuthClaims()
		return engine.ContextWithAuthClaims(t.Context(), claims)
	}
	f.owner = user(tenantID, tenantID+1, "owner", "创建者")
	f.user = user(tenantID, tenantID+2, "applicant", "申请人")
	f.other = user(tenantID, tenantID+3, "other", "")
	f.foreign = user(tenantID+1, tenantID+4, "foreign", "其他租户")
	var created *appv1.CreateLedgerFamilyResponse
	created, err = f.family.CreateFamily(f.owner, &appv1.CreateLedgerFamilyRequest{Family: &appv1.LedgerFamilyData{Name: "测试家庭"}})
	if err != nil || created.GetFamilyId() == 0 {
		t.Fatalf("创建家庭失败：%v，%v", created, err)
	}
	f.familyID = created.FamilyId
	return f
}

// qr 获取指定家庭创建者的有效动态码。
func (f *familyTest) qr(ctx context.Context, refresh bool) string {
	f.Helper()
	qr, err := f.family.GetInviteQr(ctx, &appv1.GetInviteQrRequest{Refresh: refresh})
	if err != nil || qr.GetToken() == "" || qr.GetValidSeconds() <= 0 || qr.GetExpiresAt() == "" {
		f.Fatalf("获取动态码失败：%v，%v", qr, err)
	}
	return qr.Token
}

// apply 每次申请都重新获取动态码，并按申请人实际看到的版本构建审批请求。
func (f *familyTest) apply(ctx context.Context) *appv1.ReviewApplicationRequest {
	f.Helper()
	f.ok(f.members.ApplyFamily(ctx, &appv1.ApplyFamilyRequest{Token: f.qr(f.owner, false)}))
	state, err := f.family.GetFamily(ctx, &appv1.GetLedgerFamilyRequest{})
	if err != nil || state.GetApplicationId() <= 0 || state.ApplicationVersion <= 0 || state.FamilyId != 0 || state.PendingFamilyName != "测试家庭" {
		f.Fatalf("待审用户不应拥有正式家庭：%v，%v", state, err)
	}
	return &appv1.ReviewApplicationRequest{MemberId: state.ApplicationId, ApplicationVersion: state.ApplicationVersion, Approve: true}
}

// list 查询当前用户可见的成员及申请。
func (f *familyTest) list(ctx context.Context) *appv1.ListLedgerFamilyMembersResponse {
	f.Helper()
	list, err := f.members.ListMembers(ctx, &appv1.ListLedgerFamilyMembersRequest{})
	if err != nil {
		f.Fatal(err)
	}
	return list
}

// checkFamily 核实当前家庭归属及待审状态已清除。
func (f *familyTest) checkFamily(ctx context.Context, id int64) {
	f.Helper()
	state, err := f.family.GetFamily(ctx, &appv1.GetLedgerFamilyRequest{})
	if err != nil || state.FamilyId != id || state.ApplicationId != 0 || state.PendingFamilyName != "" ||
		(id != 0 && (state.Role != familyMember || state.MemberCount != 2)) {
		f.Fatalf("期望家庭 %d 且无待审申请，实际 %v，%v", id, state, err)
	}
}

// ok 检查无需读取响应的操作是否成功。
func (f *familyTest) ok(_ any, err error) {
	f.Helper()
	if err != nil {
		f.Fatal(err)
	}
}

// denied 确认请求被业务规则拒绝，避免将数据库异常误判为通过。
func (f *familyTest) denied(_ any, err error) {
	f.Helper()
	if code := errors.Code(err); code < 400 || code >= 500 {
		f.Fatalf("期望业务拒绝，实际错误：%v", err)
	}
}

// openFamilyTestDB 只允许显式指定的本机测试库，不读取应用数据库配置。
func openFamilyTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("LEDGER_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("未设置 LEDGER_TEST_MYSQL_DSN，跳过 MySQL 集成测试")
	}
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil || cfg.DBName != "ledger_qr_test" {
		t.Fatal("LEDGER_TEST_MYSQL_DSN 必须指向 ledger_qr_test")
	}
	if cfg.Net != "unix" {
		var host string
		host, _, err = net.SplitHostPort(cfg.Addr)
		if err != nil || cfg.Net != "tcp" || (host != "localhost" && !net.ParseIP(host).IsLoopback()) {
			t.Fatal("仅允许本机 MySQL 测试库")
		}
	}
	cfg.ParseTime, cfg.Loc, cfg.MultiStatements = true, time.Local, false
	var db *gorm.DB
	db, err = gorm.Open(mysql.Open(cfg.FormatDSN()))
	if err != nil {
		t.Fatal(err)
	}
	prepareFamilyTestDB(t, db, &models.LedgerFamily{}, &models.LedgerFamilyMember{})
	return db
}

// openFamilyScopeTestDB 通过真实客户端安装租户、数据权限和审计回调，复现移动端默认角色的访问路径。
func openFamilyScopeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	driver.Opens["ledger-family-sqlite"] = sqlite.Open
	modelList := data.Models()
	client, cleanup, err := kitgorm.NewGormClient(&configv1.Data_Database{Driver: "ledger-family-sqlite", Source: filepath.Join(t.TempDir(), "ledger.db")}, kitgorm.WithMigrateModels(modelList...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	for _, item := range modelList {
		// SQLite 自增主键必须声明为 INTEGER，其他列沿用真实业务模型。
		stmt := &gorm.Statement{DB: client.DB}
		if err = stmt.Parse(item); err != nil {
			t.Fatal(err)
		}
		stmt.Schema.FieldsByName["ID"].DataType = schema.Int
	}
	prepareFamilyTestDB(t, client.DB, modelList...)
	return client.DB
}

// prepareFamilyTestDB 创建家庭测试所需的表，并在测试结束后释放连接。
func prepareFamilyTestDB(t *testing.T, db *gorm.DB, tables ...any) {
	t.Helper()
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err = pool.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = db.AutoMigrate(tables...); err != nil {
		t.Fatal(err)
	}
	if err = db.Table("base_user").AutoMigrate(&testLedgerUser{}); err != nil {
		t.Fatal(err)
	}
}

// testLedgerUser 只保留家庭成员和管理端流水查询需要的用户字段。
type testLedgerUser struct {
	ID        int64 `gorm:"primaryKey;autoIncrement:false"`
	TenantID  int64
	UserName  string `gorm:"size:50"`
	NickName  string `gorm:"size:128"`
	DeletedAt int64  `gorm:"not null;default:0"`
}
