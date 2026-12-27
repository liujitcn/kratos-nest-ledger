package admin

import (
	"context"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"

	"github.com/liujitcn/gorm-kit/repository"
	"gorm.io/gorm"
)

// LedgerFamilyMemberCase 是管理端家庭成员只读查询业务实例。
type LedgerFamilyMemberCase struct {
	*biz.BaseCase
	memberRepo *data.LedgerFamilyMemberRepository
}

// NewLedgerFamilyMemberCase 创建管理端家庭成员查询业务实例。
func NewLedgerFamilyMemberCase(baseCase *biz.BaseCase, memberRepo *data.LedgerFamilyMemberRepository) *LedgerFamilyMemberCase {
	return &LedgerFamilyMemberCase{BaseCase: baseCase, memberRepo: memberRepo}
}

// PageLedgerFamilyMember 分页查询当前租户的家庭成员关系和用户名。
func (c *LedgerFamilyMemberCase) PageLedgerFamilyMember(ctx context.Context, req *adminv1.PageLedgerFamilyMemberRequest) (*adminv1.PageLedgerFamilyMemberResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	pageNum, pageSize := normalizeAdminPage(req.GetPageNum(), req.GetPageSize())
	query := c.memberRepo.Query(ctx).LedgerFamilyMember
	opts := []repository.QueryOption{
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Order(query.JoinedAt.Desc()),
		repository.Order(query.ID.Desc()),
	}
	if req.GetFamilyId() > 0 {
		opts = append(opts, repository.Where(query.FamilyID.Eq(req.GetFamilyId())))
	}
	if req.GetUserId() > 0 {
		opts = append(opts, repository.Where(query.UserID.Eq(req.GetUserId())))
	}
	if req.GetRole() != commonv1.LedgerFamilyMemberRole_LEDGER_FAMILY_MEMBER_ROLE_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Role.Eq(int32(req.GetRole()))))
	}
	if req.GetStatus() != commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Status.Eq(int32(req.GetStatus()))))
	}
	var items []*models.LedgerFamilyMember
	var total int64
	items, total, err = c.memberRepo.Page(ctx, pageNum, pageSize, opts...)
	if err != nil {
		return nil, err
	}
	result := &adminv1.PageLedgerFamilyMemberResponse{Members: make([]*adminv1.LedgerFamilyMember, 0, len(items)), Total: int32(total)}
	userIDs := make([]int64, 0, len(items))
	for _, item := range items {
		userIDs = append(userIDs, item.UserID)
	}
	var names map[int64]string
	names, err = loadAdminLedgerUserNames(query.WithContext(ctx).UnderlyingDB(), authInfo.TenantId, userIDs)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		member := c.toDTO(item)
		member.UserName = names[item.UserID]
		result.Members = append(result.Members, member)
	}
	return result, nil
}

// toDTO 将家庭成员模型转换为管理端查询响应。
func (c *LedgerFamilyMemberCase) toDTO(item *models.LedgerFamilyMember) *adminv1.LedgerFamilyMember {
	member := &adminv1.LedgerFamilyMember{Id: item.ID, TenantId: item.TenantID, FamilyId: item.FamilyID, UserId: item.UserID, Role: commonv1.LedgerFamilyMemberRole(item.Role), Status: commonv1.LedgerFamilyMemberStatus(item.Status), VisibleFrom: formatAdminLedgerDate(item.VisibleFrom), VisibleUntil: formatAdminLedgerDate(item.VisibleUntil), LeftAt: formatAdminLedgerDate(item.LeftAt)}
	if item.JoinedAt != nil {
		member.JoinedAt = formatAdminLedgerTime(*item.JoinedAt)
	}
	return member
}

// loadAdminLedgerUserNames 批量查询当前租户内未删除用户的用户名。
func loadAdminLedgerUserNames(db *gorm.DB, tenantID int64, userIDs []int64) (map[int64]string, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	var users []struct {
		ID       int64
		UserName string
	}
	err := db.Table("base_user").Select("id", "user_name").Where(map[string]any{"tenant_id": tenantID, "id": userIDs, "deleted_at": 0}).Find(&users).Error
	if err != nil {
		return nil, err
	}
	names := make(map[int64]string, len(users))
	for _, user := range users {
		names[user.ID] = user.UserName
	}
	return names, nil
}

// formatAdminLedgerDate 格式化管理端日期字段。
func formatAdminLedgerDate(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02")
}
