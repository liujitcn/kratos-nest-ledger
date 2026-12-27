package admin

import (
	"context"
	"encoding/json"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	commonv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/common/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"

	"github.com/liujitcn/gorm-kit/repository"
	"gorm.io/gen/field"
)

// LedgerTransactionCase 是管理端交易流水只读查询业务实例。
type LedgerTransactionCase struct {
	*biz.BaseCase
	transactionRepo *data.LedgerTransactionRepository
	categoryRepo    *data.LedgerCategoryRepository
	channelRepo     *data.LedgerPaymentChannelRepository
}

// NewLedgerTransactionCase 创建管理端交易流水查询业务实例。
func NewLedgerTransactionCase(baseCase *biz.BaseCase, transactionRepo *data.LedgerTransactionRepository, categoryRepo *data.LedgerCategoryRepository, channelRepo *data.LedgerPaymentChannelRepository) *LedgerTransactionCase {
	return &LedgerTransactionCase{BaseCase: baseCase, transactionRepo: transactionRepo, categoryRepo: categoryRepo, channelRepo: channelRepo}
}

// PageLedgerTransaction 分页查询当前租户的交易流水，批量加载归属用户名。
func (c *LedgerTransactionCase) PageLedgerTransaction(ctx context.Context, req *adminv1.PageLedgerTransactionRequest) (*adminv1.PageLedgerTransactionResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	var start, end time.Time
	start, end, err = parseAdminLedgerRange(req.GetMonth(), req.GetCreatedAt())
	if err != nil {
		return nil, err
	}
	pageNum, pageSize := normalizeAdminPage(req.GetPageNum(), req.GetPageSize())
	query := c.transactionRepo.Query(ctx).LedgerTransaction
	opts := []repository.QueryOption{
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
		repository.Where(query.CreatedAt.Gte(start)),
		repository.Where(query.CreatedAt.Lt(end)),
		repository.Order(query.CreatedAt.Desc()),
		repository.Order(query.ID.Desc()),
	}
	if req.GetDirection() != commonv1.LedgerDirection_LEDGER_DIRECTION_UNSPECIFIED {
		opts = append(opts, repository.Where(query.Direction.Eq(int32(req.GetDirection()))))
	}
	if req.GetCategoryId() > 0 {
		opts = append(opts, repository.Where(query.CategoryID.Eq(req.GetCategoryId())))
	}
	if req.GetPaymentChannelId() > 0 {
		opts = append(opts, repository.Where(query.PaymentChannelID.Eq(req.GetPaymentChannelId())))
	}
	if req.GetCreatedBy() > 0 {
		opts = append(opts, repository.Where(query.CreatedBy.Eq(req.GetCreatedBy())))
	}
	if req.GetUserName() != "" {
		users := query.WithContext(ctx).UnderlyingDB().Table("base_user").Select("id").
			Where(map[string]any{"tenant_id": authInfo.TenantId, "deleted_at": 0}).
			Where(field.NewString("base_user", "user_name").Like("%" + req.GetUserName() + "%"))
		opts = append(opts, repository.Where(field.ContainsSubQuery([]field.Expr{query.CreatedBy}, users)))
	}
	var items []*models.LedgerTransaction
	var total int64
	items, total, err = c.transactionRepo.Page(ctx, pageNum, pageSize, opts...)
	if err != nil {
		return nil, err
	}
	userIDs := make([]int64, 0, len(items))
	for _, item := range items {
		userIDs = append(userIDs, item.CreatedBy)
	}
	var names map[int64]string
	names, err = loadAdminLedgerUserNames(query.WithContext(ctx).UnderlyingDB(), authInfo.TenantId, userIDs)
	if err != nil {
		return nil, err
	}
	result := make([]*adminv1.LedgerTransaction, len(items))
	for i, item := range items {
		result[i], err = c.toDTO(ctx, item, names[item.CreatedBy])
		if err != nil {
			return nil, err
		}
	}
	return &adminv1.PageLedgerTransactionResponse{Transactions: result, Total: int32(total)}, nil
}

// GetLedgerTransaction 查询当前租户的交易流水详情和归属用户名。
func (c *LedgerTransactionCase) GetLedgerTransaction(ctx context.Context, id int64) (*adminv1.LedgerTransaction, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	query := c.transactionRepo.Query(ctx).LedgerTransaction
	var item *models.LedgerTransaction
	item, err = c.transactionRepo.Find(ctx,
		repository.Where(query.ID.Eq(id)),
		repository.Where(query.TenantID.Eq(authInfo.TenantId)),
	)
	if err != nil {
		return nil, errorsx.ResourceNotFound("交易流水不存在").WithCause(err)
	}
	var names map[int64]string
	names, err = loadAdminLedgerUserNames(query.WithContext(ctx).UnderlyingDB(), authInfo.TenantId, []int64{item.CreatedBy})
	if err != nil {
		return nil, err
	}
	return c.toDTO(ctx, item, names[item.CreatedBy])
}

// toDTO 将交易模型和归属用户名转换为管理端查询响应。
func (c *LedgerTransactionCase) toDTO(ctx context.Context, item *models.LedgerTransaction, userName string) (*adminv1.LedgerTransaction, error) {
	categoryName, categoryIcon, err := c.categoryInfo(ctx, item.TenantID, item.CategoryID)
	if err != nil {
		return nil, err
	}
	var channelName string
	channelName, err = c.channelInfo(ctx, item.TenantID, item.PaymentChannelID)
	if err != nil {
		return nil, err
	}
	return &adminv1.LedgerTransaction{
		Id:                 item.ID,
		TenantId:           item.TenantID,
		CreatedBy:          item.CreatedBy,
		UpdatedBy:          item.UpdatedBy,
		Direction:          commonv1.LedgerDirection(item.Direction),
		CategoryId:         item.CategoryID,
		CategoryName:       categoryName,
		CategoryIcon:       categoryIcon,
		PaymentChannelId:   item.PaymentChannelID,
		PaymentChannelName: channelName,
		Amount:             item.Amount,
		AttachmentPaths:    decodeAdminLedgerAttachments(item.AttachmentPaths),
		CreatedAt:          formatAdminLedgerTime(item.CreatedAt),
		UpdatedAt:          formatAdminLedgerTime(item.UpdatedAt),
		UserName:           userName,
	}, nil
}

// categoryInfo 查询交易关联的类目信息，保留已软删除的历史引用。
func (c *LedgerTransactionCase) categoryInfo(ctx context.Context, tenantID, categoryID int64) (string, string, error) {
	query := c.categoryRepo.Query(ctx).LedgerCategory
	item, err := query.WithContext(ctx).Unscoped().Where(query.ID.Eq(categoryID), query.TenantID.Eq(tenantID)).First()
	if err != nil {
		return "", "", err
	}
	return item.Name, item.Icon, nil
}

// channelInfo 查询交易关联的支付渠道信息，保留已软删除的历史引用。
func (c *LedgerTransactionCase) channelInfo(ctx context.Context, tenantID, channelID int64) (string, error) {
	if channelID == 0 {
		return "", nil
	}
	query := c.channelRepo.Query(ctx).LedgerPaymentChannel
	item, err := query.WithContext(ctx).Unscoped().Where(query.ID.Eq(channelID), query.TenantID.Eq(tenantID)).First()
	if err != nil {
		return "", err
	}
	return item.Name, nil
}

// parseAdminLedgerRange 将交易起止日期转换为左闭右开区间，未选日期时沿用按月查询。
func parseAdminLedgerRange(month string, dates []string) (time.Time, time.Time, error) {
	var start time.Time
	var err error
	if len(dates) == 0 {
		if month == "" {
			month = time.Now().Format("2006-01")
		}
		start, err = time.ParseInLocation("2006-01", month, time.Local)
		if err != nil {
			return time.Time{}, time.Time{}, errorsx.InvalidArgument("月份格式无效")
		}
		return start, start.AddDate(0, 1, 0), nil
	}
	if len(dates) != 2 {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("起始日期和结束日期必须同时填写")
	}
	start, err = time.ParseInLocation(time.DateOnly, dates[0], time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("起始日期格式无效")
	}
	var end time.Time
	end, err = time.ParseInLocation(time.DateOnly, dates[1], time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("结束日期格式无效")
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("结束日期不得早于起始日期")
	}
	return start, end.AddDate(0, 0, 1), nil
}

// normalizeAdminPage 规范管理端分页参数。
func normalizeAdminPage(pageNum, pageSize int64) (int64, int64) {
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return pageNum, pageSize
}

// decodeAdminLedgerAttachments 解码交易附件路径数组。
func decodeAdminLedgerAttachments(value string) []string {
	if value == "" {
		return []string{}
	}
	var paths []string
	if err := json.Unmarshal([]byte(value), &paths); err != nil {
		return []string{}
	}
	return paths
}

// formatAdminLedgerTime 格式化管理端时间字段。
func formatAdminLedgerTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}
