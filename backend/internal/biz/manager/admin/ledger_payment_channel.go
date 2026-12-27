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

// LedgerPaymentChannelCase 是系统支付渠道的业务实例。
type LedgerPaymentChannelCase struct {
	*biz.BaseCase
	tx data.Transaction
	*data.LedgerPaymentChannelRepository
}

// NewLedgerPaymentChannelCase 创建系统支付渠道业务实例。
func NewLedgerPaymentChannelCase(baseCase *biz.BaseCase, tx data.Transaction, repo *data.LedgerPaymentChannelRepository) *LedgerPaymentChannelCase {
	return &LedgerPaymentChannelCase{BaseCase: baseCase, tx: tx, LedgerPaymentChannelRepository: repo}
}

// PageLedgerPaymentChannel 分页查询系统支付渠道。
func (c *LedgerPaymentChannelCase) PageLedgerPaymentChannel(ctx context.Context, req *adminv1.PageLedgerPaymentChannelRequest) (*adminv1.PageLedgerPaymentChannelResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.Query(ctx).LedgerPaymentChannel
	opts := make([]repository.QueryOption, 0, 6)
	opts = append(opts,
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Where(query.OwnerType.Eq(int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM))),
		repository.Order(query.SortOrder.Asc()),
		repository.Order(query.CreatedAt.Desc()),
	)
	if req.GetName() != "" {
		opts = append(opts, repository.Where(query.Name.Like("%"+req.GetName()+"%")))
	}
	if req.GetStatus() != commonv1.Status_STATUS_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Status.Eq(int32(req.GetStatus()))))
	}
	list, total, err := c.Page(ctx, req.GetPageNum(), req.GetPageSize(), opts...)
	if err != nil {
		return nil, err
	}
	items := make([]*adminv1.LedgerPaymentChannel, 0, len(list))
	for _, item := range list {
		items = append(items, c.toDTO(item))
	}
	return &adminv1.PageLedgerPaymentChannelResponse{PaymentChannels: items, Total: int32(total)}, nil
}

// GetLedgerPaymentChannel 查询系统支付渠道详情。
func (c *LedgerPaymentChannelCase) GetLedgerPaymentChannel(ctx context.Context, id int64) (*adminv1.LedgerPaymentChannel, error) {
	item, err := c.findSystemPaymentChannel(ctx, id)
	if err != nil {
		return nil, err
	}
	return c.toDTO(item), nil
}

// CreateLedgerPaymentChannel 创建系统支付渠道。
func (c *LedgerPaymentChannelCase) CreateLedgerPaymentChannel(ctx context.Context, channel *adminv1.LedgerPaymentChannel) (*adminv1.LedgerPaymentChannel, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	if channel == nil || channel.GetName() == "" {
		return nil, errorsx.InvalidArgument("渠道名称不能为空")
	}
	now := time.Now()
	item := &models.LedgerPaymentChannel{
		TenantID:  authInfo.TenantId,
		OwnerType: int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM),
		Name:      channel.GetName(),
		IconType:  int32(channel.GetIconType()),
		Icon:      channel.GetIcon(),
		SortOrder: channel.GetSortOrder(),
		Status:    int32(channel.GetStatus()),
		CreatedBy: authInfo.UserId,
		UpdatedBy: authInfo.UserId,
		CreatedAt: now,
		UpdatedAt: now,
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
			return nil, errorsx.UniqueConflict("系统支付渠道名称重复", "ledger_payment_channel", "name", "unique_ledger_payment_channel_name").WithCause(err)
		}
		return nil, err
	}
	return c.toDTO(item), nil
}

// UpdateLedgerPaymentChannel 更新系统支付渠道。
func (c *LedgerPaymentChannelCase) UpdateLedgerPaymentChannel(ctx context.Context, channel *adminv1.LedgerPaymentChannel) (*adminv1.LedgerPaymentChannel, error) {
	if channel == nil || channel.GetId() <= 0 {
		return nil, errorsx.InvalidArgument("支付渠道ID无效")
	}
	oldItem, err := c.findSystemPaymentChannel(ctx, channel.GetId())
	if err != nil {
		return nil, err
	}
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	item := &models.LedgerPaymentChannel{
		ID:        oldItem.ID,
		TenantID:  oldItem.TenantID,
		OwnerType: oldItem.OwnerType,
		Name:      channel.GetName(),
		IconType:  int32(channel.GetIconType()),
		Icon:      channel.GetIcon(),
		SortOrder: channel.GetSortOrder(),
		Status:    int32(channel.GetStatus()),
		CreatedBy: oldItem.CreatedBy,
		UpdatedBy: authInfo.UserId,
		CreatedAt: oldItem.CreatedAt,
		UpdatedAt: time.Now(),
	}
	if item.Name == "" {
		return nil, errorsx.InvalidArgument("渠道名称不能为空")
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
			return nil, errorsx.UniqueConflict("系统支付渠道名称重复", "ledger_payment_channel", "name", "unique_ledger_payment_channel_name").WithCause(err)
		}
		return nil, err
	}
	return c.toDTO(item), nil
}

// DeleteLedgerPaymentChannel 删除系统支付渠道。
func (c *LedgerPaymentChannelCase) DeleteLedgerPaymentChannel(ctx context.Context, id int64) error {
	item, err := c.findSystemPaymentChannel(ctx, id)
	if err != nil {
		return err
	}
	return c.tx.Transaction(ctx, func(ctx context.Context) error {
		return c.DeleteByID(ctx, item.ID)
	})
}

// SetLedgerPaymentChannelStatus 设置系统支付渠道状态。
func (c *LedgerPaymentChannelCase) SetLedgerPaymentChannelStatus(ctx context.Context, req *adminv1.SetLedgerPaymentChannelStatusRequest) (*adminv1.LedgerPaymentChannel, error) {
	if req.GetStatus() != commonv1.Status_STATUS_ACTIVE && req.GetStatus() != commonv1.Status_STATUS_ARCHIVED {
		return nil, errorsx.InvalidArgument("支付渠道状态无效")
	}
	item, err := c.findSystemPaymentChannel(ctx, req.GetId())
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

// findSystemPaymentChannel 按租户和系统数据范围查询支付渠道。
func (c *LedgerPaymentChannelCase) findSystemPaymentChannel(ctx context.Context, id int64) (*models.LedgerPaymentChannel, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.Query(ctx).LedgerPaymentChannel
	item, err := c.Find(ctx,
		repository.Where(query.ID.Eq(id)),
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Where(query.OwnerType.Eq(int32(commonv1.OwnerType_OWNER_TYPE_SYSTEM))),
	)
	if err != nil {
		return nil, errorsx.ResourceNotFound("系统支付渠道不存在").WithCause(err)
	}
	return item, nil
}

// toDTO 将系统支付渠道模型转换为管理端响应。
func (c *LedgerPaymentChannelCase) toDTO(item *models.LedgerPaymentChannel) *adminv1.LedgerPaymentChannel {
	result := &adminv1.LedgerPaymentChannel{
		Id:        item.ID,
		OwnerType: commonv1.OwnerType(item.OwnerType),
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
