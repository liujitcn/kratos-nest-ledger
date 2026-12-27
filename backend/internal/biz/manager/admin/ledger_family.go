package admin

import (
	"context"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"

	"github.com/liujitcn/gorm-kit/repository"
)

// LedgerFamilyCase 是管理端家庭账本只读查询业务实例。
type LedgerFamilyCase struct {
	*biz.BaseCase
	familyRepo *data.LedgerFamilyRepository
	memberRepo *data.LedgerFamilyMemberRepository
}

// NewLedgerFamilyCase 创建管理端家庭账本查询业务实例。
func NewLedgerFamilyCase(baseCase *biz.BaseCase, familyRepo *data.LedgerFamilyRepository, memberRepo *data.LedgerFamilyMemberRepository) *LedgerFamilyCase {
	return &LedgerFamilyCase{BaseCase: baseCase, familyRepo: familyRepo, memberRepo: memberRepo}
}

// PageLedgerFamily 分页查询当前租户的家庭账本。
func (c *LedgerFamilyCase) PageLedgerFamily(ctx context.Context, req *adminv1.PageLedgerFamilyRequest) (*adminv1.PageLedgerFamilyResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	pageNum, pageSize := normalizeAdminPage(req.GetPageNum(), req.GetPageSize())
	query := c.familyRepo.Query(ctx).LedgerFamily
	opts := []repository.QueryOption{
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Order(query.CreatedAt.Desc()),
		repository.Order(query.ID.Desc()),
	}
	if req.GetName() != "" {
		opts = append(opts, repository.Where(query.Name.Like("%"+req.GetName()+"%")))
	}
	if req.GetStatus() != commonv1.LedgerFamilyStatus_LEDGER_FAMILY_STATUS_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Status.Eq(int32(req.GetStatus()))))
	}
	if req.GetCreatedBy() > 0 {
		opts = append(opts, repository.Where(query.CreatedBy.Eq(req.GetCreatedBy())))
	}
	items, total, err := c.familyRepo.Page(ctx, pageNum, pageSize, opts...)
	if err != nil {
		return nil, err
	}
	result := make([]*adminv1.LedgerFamily, 0, len(items))
	for _, item := range items {
		mapped, mapErr := c.toDTO(ctx, item)
		if mapErr != nil {
			return nil, mapErr
		}
		result = append(result, mapped)
	}
	return &adminv1.PageLedgerFamilyResponse{Families: result, Total: int32(total)}, nil
}

// GetLedgerFamily 查询管理端家庭账本详情。
func (c *LedgerFamilyCase) GetLedgerFamily(ctx context.Context, id int64) (*adminv1.LedgerFamily, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.familyRepo.Query(ctx).LedgerFamily
	item, err := c.familyRepo.Find(ctx, repository.Where(query.ID.Eq(id)), repository.Where(query.TenantID.Eq(authInfo.TenantId)))
	if err != nil {
		return nil, errorsx.ResourceNotFound("家庭账本不存在").WithCause(err)
	}
	return c.toDTO(ctx, item)
}

// toDTO 将家庭模型转换为管理端查询响应。
func (c *LedgerFamilyCase) toDTO(ctx context.Context, item *models.LedgerFamily) (*adminv1.LedgerFamily, error) {
	query := c.memberRepo.Query(ctx).LedgerFamilyMember
	memberCount, err := c.memberRepo.Count(ctx, repository.Where(query.TenantID.Eq(item.TenantID)), repository.Where(query.FamilyID.Eq(item.ID)), repository.Where(query.Status.Eq(int32(commonv1.LedgerFamilyMemberStatus_LEDGER_FAMILY_MEMBER_STATUS_ACTIVE))))
	if err != nil {
		return nil, err
	}
	return &adminv1.LedgerFamily{Id: item.ID, TenantId: item.TenantID, Name: item.Name, Status: commonv1.LedgerFamilyStatus(item.Status), MemberCount: int32(memberCount), CreatedBy: item.CreatedBy, CreatedAt: formatAdminLedgerTime(item.CreatedAt), UpdatedAt: formatAdminLedgerTime(item.UpdatedAt)}, nil
}
