package admin

import (
	"context"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"

	"github.com/liujitcn/gorm-kit/repository"
)

// LedgerCategoryCase 是系统记账类目的业务实例。
type LedgerCategoryCase struct {
	*biz.BaseCase
	tx data.Transaction
	*data.LedgerCategoryRepository
}

// NewLedgerCategoryCase 创建系统记账类目业务实例。
func NewLedgerCategoryCase(baseCase *biz.BaseCase, tx data.Transaction, repo *data.LedgerCategoryRepository) *LedgerCategoryCase {
	return &LedgerCategoryCase{BaseCase: baseCase, tx: tx, LedgerCategoryRepository: repo}
}

// PageLedgerCategory 分页查询系统记账类目。
func (c *LedgerCategoryCase) PageLedgerCategory(ctx context.Context, req *adminv1.PageLedgerCategoryRequest) (*adminv1.PageLedgerCategoryResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.Query(ctx).LedgerCategory
	opts := make([]repository.QueryOption, 0, 7)
	opts = append(opts,
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Where(query.OwnerType.Eq(int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM))),
		repository.Order(query.SortOrder.Asc()),
		repository.Order(query.CreatedAt.Desc()),
	)
	if req.GetName() != "" {
		opts = append(opts, repository.Where(query.Name.Like("%"+req.GetName()+"%")))
	}
	if req.GetDirection() != commonv1.LedgerDirection_LEDGER_DIRECTION_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Direction.Eq(int32(req.GetDirection()))))
	}
	if req.GetStatus() != commonv1.Status_STATUS_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Status.Eq(int32(req.GetStatus()))))
	}
	list, total, err := c.Page(ctx, req.GetPageNum(), req.GetPageSize(), opts...)
	if err != nil {
		return nil, err
	}
	items := make([]*adminv1.LedgerCategory, 0, len(list))
	for _, item := range list {
		items = append(items, c.toDTO(item))
	}
	return &adminv1.PageLedgerCategoryResponse{Categories: items, Total: int32(total)}, nil
}

// GetLedgerCategory 查询系统记账类目详情。
func (c *LedgerCategoryCase) GetLedgerCategory(ctx context.Context, id int64) (*adminv1.LedgerCategory, error) {
	item, err := c.findSystemCategory(ctx, id)
	if err != nil {
		return nil, err
	}
	return c.toDTO(item), nil
}

// CreateLedgerCategory 创建系统记账类目。
func (c *LedgerCategoryCase) CreateLedgerCategory(ctx context.Context, category *adminv1.LedgerCategory) (*adminv1.LedgerCategory, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	if category == nil || category.GetName() == "" {
		return nil, errorsx.InvalidArgument("类目名称不能为空")
	}
	now := time.Now()
	item := &models.LedgerCategory{
		TenantID:  authInfo.TenantId,
		OwnerType: int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM),
		Direction: int32(category.GetDirection()),
		Name:      category.GetName(),
		IconType:  int32(category.GetIconType()),
		Icon:      category.GetIcon(),
		SortOrder: category.GetSortOrder(),
		Status:    int32(category.GetStatus()),
		CreatedBy: authInfo.UserId,
		UpdatedBy: authInfo.UserId,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if item.Direction == int32(commonv1.LedgerDirection_LEDGER_DIRECTION_UNSPECIFIED) {
		return nil, errorsx.InvalidArgument("请选择收支方向")
	}
	if item.IconType == int32(commonv1.IconType_ICON_TYPE_UNSPECIFIED) {
		item.IconType = int32(commonv1.IconType_ICON_TYPE_ICON)
	}
	if item.Status == int32(commonv1.Status_STATUS_UNSPECIFIED) {
		item.Status = int32(commonv1.Status_STATUS_ACTIVE)
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		return c.Create(ctx, item)
	})
	if err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.UniqueConflict("系统类目名称重复", "ledger_category", "name", "unique_ledger_category_name").WithCause(err)
		}
		return nil, err
	}
	return c.toDTO(item), nil
}

// UpdateLedgerCategory 更新系统记账类目。
func (c *LedgerCategoryCase) UpdateLedgerCategory(ctx context.Context, category *adminv1.LedgerCategory) (*adminv1.LedgerCategory, error) {
	if category == nil || category.GetId() <= 0 {
		return nil, errorsx.InvalidArgument("类目ID无效")
	}
	oldItem, err := c.findSystemCategory(ctx, category.GetId())
	if err != nil {
		return nil, err
	}
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	item := &models.LedgerCategory{
		ID:        oldItem.ID,
		TenantID:  oldItem.TenantID,
		OwnerType: oldItem.OwnerType,
		Direction: int32(category.GetDirection()),
		Name:      category.GetName(),
		IconType:  int32(category.GetIconType()),
		Icon:      category.GetIcon(),
		SortOrder: category.GetSortOrder(),
		Status:    int32(category.GetStatus()),
		CreatedBy: oldItem.CreatedBy,
		UpdatedBy: authInfo.UserId,
		CreatedAt: oldItem.CreatedAt,
		UpdatedAt: time.Now(),
	}
	if item.Name == "" {
		return nil, errorsx.InvalidArgument("类目名称不能为空")
	}
	if item.Direction == int32(commonv1.LedgerDirection_LEDGER_DIRECTION_UNSPECIFIED) {
		return nil, errorsx.InvalidArgument("请选择收支方向")
	}
	if item.IconType == int32(commonv1.IconType_ICON_TYPE_UNSPECIFIED) {
		item.IconType = oldItem.IconType
	}
	if item.Status == int32(commonv1.Status_STATUS_UNSPECIFIED) {
		item.Status = oldItem.Status
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		return c.UpdateByID(ctx, item)
	})
	if err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.UniqueConflict("系统类目名称重复", "ledger_category", "name", "unique_ledger_category_name").WithCause(err)
		}
		return nil, err
	}
	return c.toDTO(item), nil
}

// DeleteLedgerCategory 删除系统记账类目。
func (c *LedgerCategoryCase) DeleteLedgerCategory(ctx context.Context, id int64) error {
	item, err := c.findSystemCategory(ctx, id)
	if err != nil {
		return err
	}
	return c.tx.Transaction(ctx, func(ctx context.Context) error {
		return c.DeleteByID(ctx, item.ID)
	})
}

// SetLedgerCategoryStatus 设置系统记账类目状态。
func (c *LedgerCategoryCase) SetLedgerCategoryStatus(ctx context.Context, req *adminv1.SetLedgerCategoryStatusRequest) (*adminv1.LedgerCategory, error) {
	if req.GetStatus() != commonv1.Status_STATUS_ACTIVE && req.GetStatus() != commonv1.Status_STATUS_ARCHIVED {
		return nil, errorsx.InvalidArgument("类目状态无效")
	}
	item, err := c.findSystemCategory(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	item.Status = int32(req.GetStatus())
	item.UpdatedBy = authInfo.UserId
	item.UpdatedAt = time.Now()
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		return c.UpdateByID(ctx, item)
	})
	if err != nil {
		return nil, err
	}
	return c.toDTO(item), nil
}

// findSystemCategory 按租户和系统数据范围查询类目。
func (c *LedgerCategoryCase) findSystemCategory(ctx context.Context, id int64) (*models.LedgerCategory, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.Query(ctx).LedgerCategory
	item, err := c.Find(ctx,
		repository.Where(query.ID.Eq(id)),
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Where(query.OwnerType.Eq(int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM))),
	)
	if err != nil {
		return nil, errorsx.ResourceNotFound("系统类目不存在").WithCause(err)
	}
	return item, nil
}

// toDTO 将系统类目模型转换为管理端响应。
func (c *LedgerCategoryCase) toDTO(item *models.LedgerCategory) *adminv1.LedgerCategory {
	result := &adminv1.LedgerCategory{
		Id:        item.ID,
		OwnerType: commonv1.OwnerType(item.OwnerType),
		Direction: commonv1.LedgerDirection(item.Direction),
		Name:      item.Name,
		IconType:  commonv1.IconType(item.IconType),
		Icon:      item.Icon,
		SortOrder: item.SortOrder,
		Status:    commonv1.Status(item.Status),
		CreatedAt: item.CreatedAt.Format(time.RFC3339Nano),
		UpdatedAt: item.UpdatedAt.Format(time.RFC3339Nano),
	}
	if item.DeletedAt != 0 {
		result.DeletedAt = time.UnixMilli(int64(item.DeletedAt)).Format(time.RFC3339Nano)
	}
	return result
}
