//go:build cgo

package admin

import (
	"database/sql"
	"testing"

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

// TestPageLedgerFamilyMember 验证家庭分页仅展示本租户未删除用户的账号。
func TestPageLedgerFamilyMember(t *testing.T) {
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
	if err = db.AutoMigrate(&models.LedgerFamilyMember{}); err != nil {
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
		{ID: 2, TenantID: 2, UserName: "foreign"},
		{ID: 3, TenantID: 1, UserName: "deleted", DeletedAt: 1},
	}).Error; err != nil {
		t.Fatal(err)
	}
	if err = db.Create(&[]models.LedgerFamilyMember{
		{ID: 1, TenantID: 1, FamilyID: 10, UserID: 1, OccupiedUserID: 1},
		{ID: 2, TenantID: 1, FamilyID: 10, UserID: 2, OccupiedUserID: 2},
		{ID: 3, TenantID: 1, FamilyID: 10, UserID: 3, OccupiedUserID: 3},
		{ID: 4, TenantID: 1, FamilyID: 11, UserID: 4, OccupiedUserID: 4},
		{ID: 5, TenantID: 2, FamilyID: 10, UserID: 2, OccupiedUserID: 2},
	}).Error; err != nil {
		t.Fatal(err)
	}
	clients := map[string]*kitgorm.Client{kitgorm.DefaultClientName: {DB: db}}
	var provider *data.Data
	provider, err = data.NewData(clients)
	if err != nil {
		t.Fatal(err)
	}
	members := NewLedgerFamilyMemberCase(&biz.BaseCase{GormClients: clients}, data.NewLedgerFamilyMemberRepository(provider))
	claims := (&authdata.UserTokenPayload{TenantId: 1, UserId: 1, UserName: "owner"}).MakeAuthClaims()
	ctx := engine.ContextWithAuthClaims(t.Context(), claims)
	var page *adminv1.PageLedgerFamilyMemberResponse
	page, err = members.PageLedgerFamilyMember(ctx, &adminv1.PageLedgerFamilyMemberRequest{FamilyId: 10, PageNum: 1, PageSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Members) != 3 {
		t.Fatalf("家庭成员数量不符：%v", page)
	}
	wantNames := map[int64]string{1: "owner", 2: "", 3: ""}
	for _, member := range page.Members {
		name, ok := wantNames[member.UserId]
		if !ok || member.TenantId != 1 || member.FamilyId != 10 || member.UserName != name {
			t.Fatalf("家庭成员或用户名不符：%v", member)
		}
	}
	page, err = members.PageLedgerFamilyMember(ctx, &adminv1.PageLedgerFamilyMemberRequest{FamilyId: 10, PageNum: 2, PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 3 || len(page.Members) != 1 || page.Members[0].UserName != "owner" {
		t.Fatalf("家庭成员翻页结果不符：%v", page)
	}
}
