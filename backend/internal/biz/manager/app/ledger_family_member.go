package app

import (
	"context"
	"errors"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

const (
	familyOwner     = int32(commonv1.LedgerFamilyMemberRole_LEDGER_FAMILY_MEMBER_ROLE_OWNER)
	familyMember    = int32(commonv1.LedgerFamilyMemberRole_LEDGER_FAMILY_MEMBER_ROLE_MEMBER)
	memberActive    = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_ACTIVE)
	memberLeft      = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_LEFT)
	memberRevoked   = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_REVOKED)
	memberPending   = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_PENDING)
	memberRejected  = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_REJECTED)
	memberWithdrawn = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_WITHDRAWN)
	memberExpired   = int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_EXPIRED)
)

// LedgerFamilyMemberCase 负责家庭成员业务。
type LedgerFamilyMemberCase struct {
	*biz.BaseCase
	tx         data.Transaction
	familyRepo *data.LedgerFamilyRepository
	memberRepo *data.LedgerFamilyMemberRepository
}

// NewLedgerFamilyMemberCase 创建家庭成员业务实例。
func NewLedgerFamilyMemberCase(baseCase *biz.BaseCase, tx data.Transaction, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository) *LedgerFamilyMemberCase {
	return &LedgerFamilyMemberCase{BaseCase: baseCase, tx: tx, familyRepo: familyRepo, memberRepo: memberRepo}
}

// ListMembers 按昵称展示正式成员，仅向创建者附带有效的入户申请。
func (c *LedgerFamilyMemberCase) ListMembers(ctx context.Context, _ *appv1.ListLedgerFamilyMembersRequest) (*appv1.ListLedgerFamilyMembersResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var family *models.LedgerFamily
	family, err = findCurrentLedgerFamily(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	q := c.memberRepo.Query(ctx).LedgerFamilyMember
	var items []*models.LedgerFamilyMember
	items, err = q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.FamilyID.Eq(family.ID), q.Status.Eq(memberActive)).Find()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		if item.UserID == authInfo.UserId && item.Role == familyOwner && family.CreatedBy == item.UserID && family.Status == ledgerStatusActive {
			var pending []*models.LedgerFamilyMember
			pending, err = q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.FamilyID.Eq(family.ID), q.Status.Eq(memberPending), q.AppliedAt.Gt(timeNow().Add(-familyApplicationLifetime))).Find()
			if err != nil {
				return nil, err
			}
			items = append(items, pending...)
			break
		}
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.UserID)
	}
	var names map[int64]string
	names, err = familyDisplayNames(ctx, c.memberRepo, authInfo.TenantId, ids)
	if err != nil {
		return nil, err
	}
	result := new(appv1.ListLedgerFamilyMembersResponse)
	for _, item := range items {
		member := &appv1.LedgerFamilyMemberItem{Id: item.ID, UserId: item.UserID, DisplayName: names[item.UserID], Role: item.Role, Status: item.Status, IsCurrentUser: item.UserID == authInfo.UserId}
		if item.Status == memberPending {
			member.ApplicationVersion = item.ApplicationVersion
			result.Applications = append(result.Applications, member)
			continue
		}
		member.VisibleFrom = formatLedgerDate(valueTime(item.VisibleFrom))
		member.VisibleUntil = formatLedgerDate(valueTime(item.VisibleUntil))
		result.Items = append(result.Items, member)
	}
	return result, nil
}

// ApplyFamily 以家庭行锁串行核销二维码，申请与核销同时提交或回滚。
func (c *LedgerFamilyMemberCase) ApplyFamily(ctx context.Context, req *appv1.ApplyFamilyRequest) (*appv1.ApplyFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = verifyFamilyInvite(ctx, c.familyRepo, c.memberRepo, tenantID, req.GetToken(), true)
		if err != nil {
			return err
		}
		var current *models.LedgerFamilyMember
		current, err = currentFamilyRelation(ctx, c.memberRepo, tenantID, userID)
		if err != nil {
			return err
		}
		if current != nil {
			return errorsx.Conflict("已加入家庭或有待审批申请")
		}
		if err = c.applyMembership(ctx, tenantID, family.ID, userID); err != nil {
			return err
		}
		q := c.familyRepo.Query(ctx).LedgerFamily
		var result gen.ResultInfo
		result, err = q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.ID.Eq(family.ID), q.InviteVersion.Eq(family.InviteVersion), q.InviteExpiresAt.Gt(timeNow())).UpdateSimple(q.InviteExpiresAt.Null())
		if err != nil {
			return err
		}
		if result.RowsAffected != 1 {
			return errorsx.InvalidArgument("家庭二维码无效或已失效")
		}
		return nil
	})
	if errorsx.IsDuplicateKey(err) {
		return nil, errorsx.Conflict("已加入家庭或有待审批申请")
	}
	if err != nil {
		return nil, err
	}
	return new(appv1.ApplyFamilyResponse), nil
}

// applyMembership 复用历史关系，递增申请版本以防旧审批操作命中新申请。
func (c *LedgerFamilyMemberCase) applyMembership(ctx context.Context, tenantID, familyID, userID int64) error {
	q := c.memberRepo.Query(ctx).LedgerFamilyMember
	query := q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.FamilyID.Eq(familyID), q.UserID.Eq(userID))
	member, err := query.First()
	now := timeNow()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.memberRepo.Create(ctx, &models.LedgerFamilyMember{TenantID: tenantID, FamilyID: familyID, UserID: userID, Role: familyMember, Status: memberPending, OccupiedUserID: userID, AppliedAt: &now, ApplicationVersion: 1, CreatedBy: userID, UpdatedBy: userID, CreatedAt: now, UpdatedAt: now})
	}
	if err != nil {
		return err
	}
	var result gen.ResultInfo
	result, err = query.Where(q.ID.Eq(member.ID), q.OccupiedUserID.IsNull(), q.Role.Eq(familyMember)).UpdateSimple(
		q.Status.Value(memberPending), q.OccupiedUserID.Value(userID), q.AppliedAt.Value(now), q.ApplicationVersion.Value(member.ApplicationVersion+1),
		q.JoinedAt.Null(), q.LeftAt.Null(), q.UpdatedBy.Value(userID), q.UpdatedAt.Value(now),
	)
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return errorsx.Conflict("成员关系已变更")
	}
	return nil
}

// ReviewApplication 仅允许创建者处理本家庭当前版本的有效申请。
func (c *LedgerFamilyMemberCase) ReviewApplication(ctx context.Context, req *appv1.ReviewApplicationRequest) (*appv1.ReviewApplicationResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = lockOwnedFamily(ctx, c.familyRepo, c.memberRepo, authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		q := c.memberRepo.Query(ctx).LedgerFamilyMember
		now := timeNow()
		changes := []field.AssignExpr{q.Status.Value(memberRejected), q.OccupiedUserID.Null()}
		if req.GetApprove() {
			changes = []field.AssignExpr{q.Status.Value(memberActive), q.JoinedAt.Value(now)}
		}
		return c.updateMember(ctx, authInfo.TenantId, authInfo.UserId, changes, q.FamilyID.Eq(family.ID), q.ID.Eq(req.GetMemberId()), q.Status.Eq(memberPending), q.ApplicationVersion.Eq(req.GetApplicationVersion()), q.AppliedAt.Gt(now.Add(-familyApplicationLifetime)))
	})
	if err != nil {
		return nil, err
	}
	return new(appv1.ReviewApplicationResponse), nil
}

// WithdrawApplication 申请人撤回本人尚未审批的申请。
func (c *LedgerFamilyMemberCase) WithdrawApplication(ctx context.Context, req *appv1.WithdrawApplicationRequest) (*appv1.WithdrawApplicationResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	q := c.memberRepo.Query(ctx).LedgerFamilyMember
	err = c.updateMember(ctx, authInfo.TenantId, authInfo.UserId, []field.AssignExpr{q.Status.Value(memberWithdrawn), q.OccupiedUserID.Null()}, q.UserID.Eq(authInfo.UserId), q.ID.Eq(req.GetMemberId()), q.Status.Eq(memberPending), q.ApplicationVersion.Eq(req.GetApplicationVersion()))
	if err != nil {
		return nil, err
	}
	return new(appv1.WithdrawApplicationResponse), nil
}

// RemoveMember 创建者移除本家庭的普通成员。
func (c *LedgerFamilyMemberCase) RemoveMember(ctx context.Context, req *appv1.RemoveMemberRequest) (*appv1.RemoveMemberResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		var family *models.LedgerFamily
		family, err = lockOwnedFamily(ctx, c.familyRepo, c.memberRepo, authInfo.TenantId, authInfo.UserId)
		if err != nil {
			return err
		}
		q := c.memberRepo.Query(ctx).LedgerFamilyMember
		return c.updateMember(ctx, authInfo.TenantId, authInfo.UserId, []field.AssignExpr{q.Status.Value(memberRevoked), q.OccupiedUserID.Null(), q.LeftAt.Value(timeNow())}, q.ID.Eq(req.GetMemberId()), q.FamilyID.Eq(family.ID), q.Status.Eq(memberActive))
	})
	if err != nil {
		return nil, err
	}
	return new(appv1.RemoveMemberResponse), nil
}

// LeaveFamily 普通成员退出当前家庭并释放唯一占位。
func (c *LedgerFamilyMemberCase) LeaveFamily(ctx context.Context, _ *appv1.LeaveLedgerFamilyRequest) (*appv1.LeaveLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var family *models.LedgerFamily
	family, err = findCurrentLedgerFamily(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	if family.CreatedBy == authInfo.UserId {
		return nil, errorsx.PermissionDenied("家庭创建者不能退出家庭")
	}
	q := c.memberRepo.Query(ctx).LedgerFamilyMember
	err = c.updateMember(ctx, authInfo.TenantId, authInfo.UserId, []field.AssignExpr{q.Status.Value(memberLeft), q.OccupiedUserID.Null(), q.LeftAt.Value(timeNow())}, q.FamilyID.Eq(family.ID), q.UserID.Eq(authInfo.UserId), q.Status.Eq(memberActive))
	if err != nil {
		return nil, err
	}
	return &appv1.LeaveLedgerFamilyResponse{FamilyId: family.ID, Left: true}, nil
}

// updateMember 按原状态原子更新普通成员，防止并发审批、撤回和退出相互覆盖。
func (c *LedgerFamilyMemberCase) updateMember(ctx context.Context, tenantID, operatorID int64, changes []field.AssignExpr, conditions ...gen.Condition) error {
	q := c.memberRepo.Query(ctx).LedgerFamilyMember
	changes = append(changes, q.UpdatedBy.Value(operatorID), q.UpdatedAt.Value(timeNow()))
	result, err := q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.Role.Eq(familyMember)).Where(conditions...).UpdateSimple(changes...)
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return errorsx.Conflict("成员关系已变更或申请已失效")
	}
	return nil
}

// currentFamilyRelation 以用户的唯一占位识别当前关系，排除历史记录并释放过期申请。
func currentFamilyRelation(ctx context.Context, members *data.LedgerFamilyMemberRepository, tenantID, userID int64) (*models.LedgerFamilyMember, error) {
	q := members.Query(ctx).LedgerFamilyMember
	query := q.WithContext(ctx).Where(q.TenantID.Eq(tenantID), q.UserID.Eq(userID), q.OccupiedUserID.Eq(userID))
	member, err := query.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	now := timeNow()
	if member.Status == memberPending && !member.AppliedAt.After(now.Add(-familyApplicationLifetime)) {
		var result gen.ResultInfo
		result, err = query.Where(q.ID.Eq(member.ID), q.Status.Eq(memberPending), q.ApplicationVersion.Eq(member.ApplicationVersion)).UpdateSimple(q.Status.Value(memberExpired), q.OccupiedUserID.Null(), q.UpdatedAt.Value(now), q.UpdatedBy.Value(userID))
		if err != nil {
			return nil, err
		}
		if result.RowsAffected != 1 {
			return nil, errorsx.Conflict("成员关系已变更")
		}
		return nil, nil
	}
	return member, nil
}

// familyDisplayNames 按租户批量读取昵称；未设置昵称的用户不在结果中，占位文案由客户端按语言展示。
func familyDisplayNames(ctx context.Context, members *data.LedgerFamilyMemberRepository, tenantID int64, ids []int64) (map[int64]string, error) {
	names := make(map[int64]string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}
	var users []struct {
		ID       int64
		NickName string
	}
	db := members.Query(ctx).LedgerFamilyMember.WithContext(ctx).UnderlyingDB()
	err := db.Table("base_user").Select("id", "nick_name").Where(map[string]any{"tenant_id": tenantID, "id": ids, "deleted_at": 0}).Find(&users).Error
	if err != nil {
		return nil, err
	}
	for _, user := range users {
		if user.NickName != "" {
			names[user.ID] = user.NickName
		}
	}
	return names, nil
}

// valueTime 解引用可空时间。
func valueTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}

// listCurrentLedgerFamilyMembers 查询当前用户可见的家庭成员关系。
func listCurrentLedgerFamilyMembers(ctx context.Context, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository, userID int64, tenantID int64) ([]*models.LedgerFamilyMember, error) {
	family, err := findCurrentLedgerFamily(ctx, familyRepo, memberRepo, userID, tenantID)
	if err != nil {
		return nil, err
	}
	query := memberRepo.Query(ctx).LedgerFamilyMember
	return query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.FamilyID.Eq(family.ID), query.Status.Eq(1)).Find()
}
