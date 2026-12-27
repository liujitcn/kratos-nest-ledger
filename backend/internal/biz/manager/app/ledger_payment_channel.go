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

// LedgerPaymentChannelCase 负责移动端支付渠道业务。
type LedgerPaymentChannelCase struct {
	*biz.BaseCase
	repo *data.LedgerPaymentChannelRepository
}

// NewLedgerPaymentChannelCase 创建移动端支付渠道业务实例。
func NewLedgerPaymentChannelCase(baseCase *biz.BaseCase, repo *data.LedgerPaymentChannelRepository) *LedgerPaymentChannelCase {
	return &LedgerPaymentChannelCase{BaseCase: baseCase, repo: repo}
}

// ListPaymentChannels 查询当前用户可用的系统和自定义支付渠道。
func (c *LedgerPaymentChannelCase) ListPaymentChannels(ctx context.Context, req *appv1.ListLedgerPaymentChannelsRequest) (*appv1.ListLedgerPaymentChannelsResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	query := c.repo.Query(ctx).LedgerPaymentChannel
	systemQuery := query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.Status.Eq(ledgerStatusActive), query.OwnerType.Eq(ledgerOwnerTypeSystem))
	userQuery := query.WithContext(ctx).Where(query.TenantID.Eq(tenantID), query.Status.Eq(ledgerStatusActive), query.OwnerType.Eq(ledgerOwnerTypeUser), query.CreatedBy.Eq(userID))
	var systemItems []*models.LedgerPaymentChannel
	systemItems, err = systemQuery.Order(query.SortOrder.Asc(), query.ID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	var userItems []*models.LedgerPaymentChannel
	userItems, err = userQuery.Order(query.SortOrder.Asc(), query.ID.Asc()).Find()
	if err != nil {
		return nil, err
	}
	items := make([]*appv1.LedgerPaymentChannelItem, 0, len(systemItems)+len(userItems))
	for _, item := range userItems {
		items = append(items, ledgerPaymentChannelItem(item, true))
	}
	for _, item := range systemItems {
		items = append(items, ledgerPaymentChannelItem(item, false))
	}
	return &appv1.ListLedgerPaymentChannelsResponse{Items: items}, nil
}

// CreatePaymentChannel 创建当前用户的自定义支付渠道。
func (c *LedgerPaymentChannelCase) CreatePaymentChannel(ctx context.Context, req *appv1.CreateLedgerPaymentChannelRequest) (*appv1.CreateLedgerPaymentChannelResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	channel := req.GetPaymentChannel()
	if channel == nil || channel.GetName() == "" {
		return nil, errorsx.InvalidArgument("支付渠道名称不能为空")
	}
	userID, tenantID := authInfo.UserId, authInfo.TenantId
	item := &models.LedgerPaymentChannel{TenantID: tenantID, OwnerType: ledgerOwnerTypeUser, Name: channel.GetName(), IconType: channel.GetIconType(), Icon: channel.GetIcon(), SortOrder: channel.GetSortOrder(), Status: ledgerStatusActive, CreatedBy: userID, UpdatedBy: userID}
	if err = c.repo.Create(ctx, item); err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.Conflict("支付渠道名称已存在").WithCause(err)
		}
		return nil, err
	}
	return &appv1.CreateLedgerPaymentChannelResponse{PaymentChannel: ledgerPaymentChannelItem(item, true)}, nil
}

// UpdatePaymentChannel 更新当前用户创建的自定义支付渠道。
func (c *LedgerPaymentChannelCase) UpdatePaymentChannel(ctx context.Context, req *appv1.UpdateLedgerPaymentChannelRequest) (*appv1.UpdateLedgerPaymentChannelResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerPaymentChannel
	item, err = c.repo.FindByID(ctx, req.GetPaymentChannelId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId || item.OwnerType != ledgerOwnerTypeUser || item.CreatedBy != authInfo.UserId {
		return nil, errorsx.PermissionDenied("只能修改自己创建的支付渠道")
	}
	dataValue := req.GetPaymentChannel()
	if dataValue == nil || dataValue.GetName() == "" {
		return nil, errorsx.InvalidArgument("支付渠道名称不能为空")
	}
	item.Name = dataValue.GetName()
	item.IconType = dataValue.GetIconType()
	item.Icon = dataValue.GetIcon()
	item.SortOrder = dataValue.GetSortOrder()
	item.UpdatedBy = authInfo.UserId
	if err = c.repo.UpdateByID(ctx, item); err != nil {
		if errorsx.IsDuplicateKey(err) {
			return nil, errorsx.Conflict("支付渠道名称已存在").WithCause(err)
		}
		return nil, err
	}
	return &appv1.UpdateLedgerPaymentChannelResponse{PaymentChannel: ledgerPaymentChannelItem(item, true)}, nil
}

// DeletePaymentChannel 软删除当前租户内本人创建的自定义支付渠道。
func (c *LedgerPaymentChannelCase) DeletePaymentChannel(ctx context.Context, id int64) error {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	q := c.repo.Query(ctx).LedgerPaymentChannel
	var result gen.ResultInfo
	result, err = q.WithContext(ctx).Where(q.ID.Eq(id), q.TenantID.Eq(authInfo.TenantId),
		q.OwnerType.Eq(ledgerOwnerTypeUser), q.CreatedBy.Eq(authInfo.UserId)).Delete()
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return errorsx.PermissionDenied("只能删除自己创建的支付渠道")
	}
	return nil
}

// ledgerPaymentChannelItem 转换支付渠道返回值。
func ledgerPaymentChannelItem(item *models.LedgerPaymentChannel, editable bool) *appv1.LedgerPaymentChannelItem {
	return &appv1.LedgerPaymentChannelItem{Id: item.ID, OwnerType: item.OwnerType, Name: item.Name, IconType: item.IconType, Icon: item.Icon, SortOrder: item.SortOrder, Status: item.Status, Editable: editable}
}
