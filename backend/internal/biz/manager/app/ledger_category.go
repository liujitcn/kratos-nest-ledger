package app

import (
	"context"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gen"
)

const (
	ledgerOwnerTypeSystem int32 = 1
	ledgerOwnerTypeUser   int32 = 2
	ledgerStatusActive    int32 = 1
	ledgerStatusArchived  int32 = 2
)

// LedgerCategoryCase 负责移动端记账类目业务。
type LedgerCategoryCase struct {
	*biz.BaseCase
	repo *data.LedgerCategoryRepository
}

// NewLedgerCategoryCase 创建移动端记账类目业务实例。
func NewLedgerCategoryCase(baseCase *biz.BaseCase, repo *data.LedgerCategoryRepository) *LedgerCategoryCase {
	return &LedgerCategoryCase{BaseCase: baseCase, repo: repo}
}

// ListCategories 查询当前用户可用的系统和自定义类目。
func (c *LedgerCategoryCase) ListCategories(ctx context.Context, req *appv1.ListLedgerCategoriesRequest) (*appv1.ListLedgerCategoriesResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	query := c.repo.Query(ctx).LedgerCategory
	systemQuery := query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.Status.Eq(ledgerStatusActive), query.OwnerType.Eq(ledgerOwnerTypeSystem))
	userQuery := query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.Status.Eq(ledgerStatusActive), query.OwnerType.Eq(ledgerOwnerTypeUser), query.CreatedBy.Eq(userID))
	if req.GetDirection() != appv1.LedgerCategoryDirection_LEDGER_CATEGORY_DIRECTION_UNSPECIFIED {
		direction := int32(req.GetDirection())
		systemQuery = systemQuery.Where(query.Direction.Eq(direction))
		userQuery = userQuery.Where(query.Direction.Eq(direction))
	}
	var systemItems []*models.LedgerCategory
	systemItems, err = systemQuery.Order(query.SortOrder.Asc(), query.ID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	var userItems []*models.LedgerCategory
	userItems, err = userQuery.Order(query.SortOrder.Asc(), query.ID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	items := make([]*appv1.LedgerCategoryItem, 0, len(systemItems)+len(userItems))
	for _, item := range userItems {
		items = append(items, ledgerCategoryItem(item, true))
	}
	for _, item := range systemItems {
		items = append(items, ledgerCategoryItem(item, false))
	}
	return &appv1.ListLedgerCategoriesResponse{Items: items}, nil
}

// CreateCategory 创建当前用户的自定义类目。
func (c *LedgerCategoryCase) CreateCategory(ctx context.Context, req *appv1.CreateLedgerCategoryRequest) (*appv1.CreateLedgerCategoryResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	category := req.GetCategory()
	if category == nil || category.GetName() == "" {
		return nil, errorsx.InvalidArgument("类目名称不能为空")
	}
	if category.GetDirection() != appv1.LedgerCategoryDirection_LEDGER_CATEGORY_DIRECTION_EXPENSE && category.GetDirection() != appv1.LedgerCategoryDirection_LEDGER_CATEGORY_DIRECTION_INCOME {
		return nil, errorsx.InvalidArgument("类目收支方向无效")
	}
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	item := &models.LedgerCategory{
		TenantID:  tenantID,
		OwnerType: ledgerOwnerTypeUser,
		Direction: int32(category.GetDirection()),
		Name:      category.GetName(),
		IconType:  category.GetIconType(),
		Icon:      category.GetIcon(),
		SortOrder: category.GetSortOrder(),
		Status:    ledgerStatusActive,
		CreatedBy: userID,
		UpdatedBy: userID,
	}
	if err = c.repo.Create(ctx, item); err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.Conflict("类目名称已存在").WithCause(err)
		}
		return nil, err
	}
	return &appv1.CreateLedgerCategoryResponse{Category: ledgerCategoryItem(item, true)}, nil
}

// UpdateCategory 更新当前用户创建的自定义类目。
func (c *LedgerCategoryCase) UpdateCategory(ctx context.Context, req *appv1.UpdateLedgerCategoryRequest) (*appv1.UpdateLedgerCategoryResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var category *models.LedgerCategory
	category, err = c.repo.FindByID(ctx, req.GetCategoryId())
	if err != nil {
		return nil, err
	}
	if category.TenantID != authInfo.TenantId || category.OwnerType != ledgerOwnerTypeUser || category.CreatedBy != authInfo.UserId {
		return nil, errorsx.PermissionDenied("只能修改自己创建的类目")
	}
	dataValue := req.GetCategory()
	if dataValue == nil || dataValue.GetName() == "" {
		return nil, errorsx.InvalidArgument("类目名称不能为空")
	}
	category.Name = dataValue.GetName()
	category.IconType = dataValue.GetIconType()
	category.Icon = dataValue.GetIcon()
	category.SortOrder = dataValue.GetSortOrder()
	category.UpdatedBy = authInfo.UserId
	if err = c.repo.UpdateByID(ctx, category); err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.Conflict("类目名称已存在").WithCause(err)
		}
		return nil, err
	}
	return &appv1.UpdateLedgerCategoryResponse{Category: ledgerCategoryItem(category, true)}, nil
}

// DeleteCategory 软删除当前租户内本人创建的自定义类目。
func (c *LedgerCategoryCase) DeleteCategory(ctx context.Context, id int64) error {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	q := c.repo.Query(ctx).LedgerCategory
	var result gen.ResultInfo
	result, err = q.WithContext(ctx).Where(q.ID.Eq(id), q.TenantID.Eq(authInfo.TenantId),
		q.OwnerType.Eq(ledgerOwnerTypeUser), q.CreatedBy.Eq(authInfo.UserId)).Delete()
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return errorsx.PermissionDenied("只能删除自己创建的类目")
	}
	return nil
}

// ledgerCategoryItem 转换类目返回值。
func ledgerCategoryItem(item *models.LedgerCategory, editable bool) *appv1.LedgerCategoryItem {
	return &appv1.LedgerCategoryItem{Id: item.ID, OwnerType: item.OwnerType, Direction: appv1.LedgerCategoryDirection(item.Direction), Name: item.Name, IconType: item.IconType, Icon: item.Icon, SortOrder: item.SortOrder, Status: item.Status, Editable: editable}
}
