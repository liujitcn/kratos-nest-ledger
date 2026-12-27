package app

import (
	"context"
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	"github.com/liujitcn/kratos-kit/auth/authn/engine"
	authdata "github.com/liujitcn/kratos-kit/auth/data"
	kitgorm "github.com/liujitcn/kratos-kit/database/gorm"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	ledgerquery "github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/query"
	"gorm.io/gorm"
)

const (
	ledgerDirectionExpense int32 = 1
	ledgerDirectionIncome  int32 = 2
)

// LedgerTransactionCase 负责移动端交易流水业务。
type LedgerTransactionCase struct {
	*biz.BaseCase
	tx              data.Transaction
	transactionRepo *data.LedgerTransactionRepository
	categoryRepo    *data.LedgerCategoryRepository
	channelRepo     *data.LedgerPaymentChannelRepository
	historyRepo     *data.LedgerTransactionHistoryRepository
	familyRepo      *data.LedgerFamilyRepository
	memberRepo      *data.LedgerFamilyMemberRepository
}

// NewLedgerTransactionCase 创建移动端交易流水业务实例。
func NewLedgerTransactionCase(
	baseCase *biz.BaseCase,
	tx data.Transaction,
	transactionRepo *data.LedgerTransactionRepository,
	categoryRepo *data.LedgerCategoryRepository,
	channelRepo *data.LedgerPaymentChannelRepository,
	historyRepo *data.LedgerTransactionHistoryRepository,
	familyRepo *data.LedgerFamilyRepository,
	memberRepo *data.LedgerFamilyMemberRepository,
) *LedgerTransactionCase {
	return &LedgerTransactionCase{BaseCase: baseCase, tx: tx, transactionRepo: transactionRepo, categoryRepo: categoryRepo, channelRepo: channelRepo, historyRepo: historyRepo, familyRepo: familyRepo, memberRepo: memberRepo}
}

// ListTransactions 按日期、方向和类目分页查询交易，仅为可见的家庭流水附上成员关系 ID。
func (c *LedgerTransactionCase) ListTransactions(ctx context.Context, req *appv1.ListLedgerTransactionsRequest) (*appv1.ListLedgerTransactionsResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var start, end time.Time
	start, end, err = parseLedgerDateRange(req.GetMonth(), req.GetStartDate(), req.GetEndDate())
	if err != nil {
		return nil, err
	}
	var offset, pageSize int
	offset, pageSize, err = parseLedgerPage(req.GetPageToken(), req.GetPageSize())
	if err != nil {
		return nil, err
	}
	q := c.transactionRepo.Query(ctx)
	tx := q.LedgerTransaction
	builder := tx.WithContext(ctx).Where(tx.TenantID.Eq(authInfo.TenantId), tx.CreatedAt.Gte(start), tx.CreatedAt.Lt(end)).
		Order(tx.CreatedAt.Desc(), tx.ID.Desc())
	family := req.GetScope() == appv1.LedgerTransactionScope_LEDGER_TRANSACTION_SCOPE_FAMILY
	memberByUser := make(map[int64]*models.LedgerFamilyMember)
	if family {
		var members []*models.LedgerFamilyMember
		members, err = listCurrentLedgerFamilyMembers(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
		if err != nil {
			return nil, err
		}
		for _, member := range members {
			memberByUser[member.UserID] = member
		}
		builder = builder.Where(tx.CreatedBy.In(slices.Collect(maps.Keys(memberByUser))...))
	} else {
		builder = builder.Where(tx.CreatedBy.Eq(authInfo.UserId))
	}
	if req.GetDirection() != appv1.LedgerTransactionDirection_LEDGER_TRANSACTION_DIRECTION_UNSPECIFIED {
		builder = builder.Where(tx.Direction.Eq(int32(req.GetDirection())))
	}
	if req.GetCategoryId() > 0 {
		builder = builder.Where(tx.CategoryID.Eq(req.GetCategoryId()))
	}
	var items []*models.LedgerTransaction
	var total int64
	items, total, err = builder.FindByPage(offset, pageSize)
	if err != nil {
		return nil, err
	}
	nextToken := ""
	if next := offset + len(items); int64(next) < total {
		nextToken = strconv.Itoa(next)
	}
	if family {
		items = slices.DeleteFunc(items, func(item *models.LedgerTransaction) bool {
			member := memberByUser[item.CreatedBy]
			return member == nil || !ledgerTransactionVisibleInFamily(item.CreatedAt, member)
		})
	}
	categoryIDs := make([]int64, 0, len(items))
	channelIDs := make([]int64, 0, len(items))
	for _, item := range items {
		categoryIDs = append(categoryIDs, item.CategoryID)
		if item.PaymentChannelID > 0 {
			channelIDs = append(channelIDs, item.PaymentChannelID)
		}
	}
	var categories map[int64]*models.LedgerCategory
	var channels map[int64]string
	categories, channels, err = ledgerTransactionLabels(ctx, q, authInfo.TenantId, categoryIDs, channelIDs)
	if err != nil {
		return nil, err
	}
	result := make([]*appv1.LedgerTransactionListItem, 0, len(items))
	var ownerNames map[int64]string
	ownerNames, err = ledgerOwnerNames(ctx, c.memberRepo, items, authInfo.UserId, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		category := categories[item.CategoryID]
		editable := item.CreatedBy == authInfo.UserId
		record := ledgerTransactionListItem(item, category.Name, category.Icon, channels[item.PaymentChannelID], editable, ownerNames[item.CreatedBy])
		if family {
			record.FamilyMemberId = memberByUser[item.CreatedBy].ID
		}
		result = append(result, record)
	}
	return &appv1.ListLedgerTransactionsResponse{Items: result, NextPageToken: nextToken, Total: int32(total)}, nil
}

// GetTransaction 查询同租户内本人或有效家庭成员的交易详情。
func (c *LedgerTransactionCase) GetTransaction(ctx context.Context, req *appv1.GetLedgerTransactionRequest) (*appv1.GetLedgerTransactionResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerTransaction
	item, err = c.transactionRepo.FindByID(ctx, req.GetTransactionId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId {
		return nil, errorsx.PermissionDenied("无权查看该交易")
	}
	editable := item.CreatedBy == authInfo.UserId
	var ownerName string
	if !editable {
		var members []*models.LedgerFamilyMember
		members, err = listCurrentLedgerFamilyMembers(ctx, c.familyRepo, c.memberRepo, authInfo.UserId, authInfo.TenantId)
		if err != nil {
			return nil, errorsx.PermissionDenied("无权查看该交易")
		}
		readable := false
		for _, member := range members {
			if member.UserID == item.CreatedBy && ledgerTransactionVisibleInFamily(item.CreatedAt, member) {
				readable = true
				break
			}
		}
		if !readable {
			return nil, errorsx.PermissionDenied("无权查看该交易")
		}
		var ownerNames map[int64]string
		ownerNames, err = ledgerOwnerNames(ctx, c.memberRepo, []*models.LedgerTransaction{item}, authInfo.UserId, authInfo.TenantId)
		if err != nil {
			return nil, err
		}
		ownerName = ownerNames[item.CreatedBy]
	}
	categoryName, categoryIcon, err := c.categoryInfo(ctx, item.CategoryID, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	channelName, err := c.channelInfo(ctx, item.PaymentChannelID, authInfo.TenantId)
	if err != nil {
		return nil, err
	}
	attachments := []string{}
	if editable {
		attachments = decodeLedgerAttachments(item.AttachmentPaths)
	}
	return &appv1.GetLedgerTransactionResponse{Id: item.ID, Direction: appv1.LedgerTransactionDirection(item.Direction), CategoryId: item.CategoryID, CategoryName: categoryName, CategoryIcon: categoryIcon, PaymentChannelId: item.PaymentChannelID, PaymentChannelName: channelName, Amount: item.Amount, OccurredAt: formatLedgerTime(item.CreatedAt), AttachmentPaths: attachments, OwnerName: ownerName, Editable: editable, CreatedAt: formatLedgerTime(item.CreatedAt), UpdatedAt: formatLedgerTime(item.UpdatedAt)}, nil
}

// CreateTransaction 创建当前用户的个人交易，并记录创建后的快照。
func (c *LedgerTransactionCase) CreateTransaction(ctx context.Context, req *appv1.CreateLedgerTransactionRequest) (*appv1.CreateLedgerTransactionResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	transactionData := req.GetTransaction()
	if transactionData == nil {
		return nil, errorsx.InvalidArgument("交易数据不能为空")
	}
	if err = validateTransactionData(transactionData.GetDirection(), transactionData.GetAmount(), transactionData.GetOccurredAt()); err != nil {
		return nil, err
	}
	if err = c.validateReferences(ctx, transactionData.GetCategoryId(), transactionData.GetPaymentChannelId(), authInfo.TenantId, authInfo.UserId, int32(transactionData.GetDirection())); err != nil {
		return nil, err
	}
	var occurredAt time.Time
	occurredAt, err = parseLedgerDateTime(transactionData.GetOccurredAt())
	if err != nil {
		return nil, err
	}
	var attachmentPaths string
	attachmentPaths, err = encodeLedgerAttachments(transactionData.GetAttachmentPaths())
	if err != nil {
		return nil, err
	}
	now := timeNow()
	item := &models.LedgerTransaction{TenantID: authInfo.TenantId, Direction: int32(transactionData.GetDirection()), CategoryID: transactionData.GetCategoryId(), PaymentChannelID: transactionData.GetPaymentChannelId(), Amount: transactionData.GetAmount(), AttachmentPaths: attachmentPaths, CreatedBy: authInfo.UserId, UpdatedBy: authInfo.UserId, CreatedAt: occurredAt, UpdatedAt: now}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		if err = c.transactionRepo.Create(ctx, item); err != nil {
			return err
		}
		var history *models.LedgerTransactionHistory
		history, err = newTransactionCreateHistory(item, now)
		if err != nil {
			return err
		}
		return c.historyRepo.Create(ctx, history)
	})
	if err != nil {
		return nil, err
	}
	var result *appv1.LedgerTransactionListItem
	result, err = c.toTransactionListItem(ctx, item, true)
	if err != nil {
		return nil, err
	}
	return &appv1.CreateLedgerTransactionResponse{Transaction: result}, nil
}

// UpdateTransaction 更新当前用户的个人交易，并追加历史快照。
func (c *LedgerTransactionCase) UpdateTransaction(ctx context.Context, req *appv1.UpdateLedgerTransactionRequest) (*appv1.UpdateLedgerTransactionResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	item, err := c.transactionRepo.FindByID(ctx, req.GetTransactionId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId || item.CreatedBy != authInfo.UserId {
		return nil, errorsx.PermissionDenied("只能修改自己的交易")
	}
	transactionData := req.GetTransaction()
	if transactionData == nil {
		return nil, errorsx.InvalidArgument("交易数据不能为空")
	}
	if err = validateTransactionData(transactionData.GetDirection(), transactionData.GetAmount(), transactionData.GetOccurredAt()); err != nil {
		return nil, err
	}
	if err = c.validateReferences(ctx, transactionData.GetCategoryId(), transactionData.GetPaymentChannelId(), authInfo.TenantId, authInfo.UserId, int32(transactionData.GetDirection())); err != nil {
		return nil, err
	}
	beforeSnapshot, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	occurredAt, err := parseLedgerDateTime(transactionData.GetOccurredAt())
	if err != nil {
		return nil, err
	}
	attachmentPaths, err := encodeLedgerAttachments(transactionData.GetAttachmentPaths())
	if err != nil {
		return nil, err
	}
	item.Direction = int32(transactionData.GetDirection())
	item.CategoryID = transactionData.GetCategoryId()
	item.PaymentChannelID = transactionData.GetPaymentChannelId()
	item.Amount = transactionData.GetAmount()
	item.AttachmentPaths = attachmentPaths
	item.CreatedAt = occurredAt
	item.UpdatedAt = timeNow()
	item.UpdatedBy = authInfo.UserId
	afterSnapshot, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		if err = c.transactionRepo.UpdateByID(ctx, item); err != nil {
			return err
		}
		return c.appendHistory(ctx, item, 2, string(beforeSnapshot), string(afterSnapshot), req.GetChangeReason())
	})
	if err != nil {
		return nil, err
	}
	result, err := c.toTransactionListItem(ctx, item, true)
	if err != nil {
		return nil, err
	}
	return &appv1.UpdateLedgerTransactionResponse{Transaction: result}, nil
}

// DeleteTransaction 删除当前用户的个人交易，并保留删除前的交易快照。
func (c *LedgerTransactionCase) DeleteTransaction(ctx context.Context, req *appv1.DeleteLedgerTransactionRequest) (*appv1.DeleteLedgerTransactionResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerTransaction
	item, err = c.transactionRepo.FindByID(ctx, req.GetTransactionId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId || item.CreatedBy != authInfo.UserId {
		return nil, errorsx.PermissionDenied("只能删除自己的交易")
	}
	var beforeSnapshot []byte
	beforeSnapshot, err = json.Marshal(item)
	if err != nil {
		return nil, err
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		if err = c.appendHistory(ctx, item, 3, string(beforeSnapshot), "{}", ""); err != nil {
			return err
		}
		return c.transactionRepo.DeleteByIDs(ctx, []int64{item.ID})
	})
	if err != nil {
		return nil, err
	}
	return &appv1.DeleteLedgerTransactionResponse{TransactionId: item.ID, Deleted: true}, nil
}

// validateTransactionData 校验交易写入字段。
func validateTransactionData(direction appv1.LedgerTransactionDirection, amount int64, occurredAt string) error {
	if direction != appv1.LedgerTransactionDirection_LEDGER_TRANSACTION_DIRECTION_EXPENSE && direction != appv1.LedgerTransactionDirection_LEDGER_TRANSACTION_DIRECTION_INCOME {
		return errorsx.InvalidArgument("交易收支方向无效")
	}
	if amount <= 0 {
		return errorsx.InvalidArgument("交易金额必须大于 0")
	}
	if _, err := parseLedgerDateTime(occurredAt); err != nil {
		return err
	}
	return nil
}

// validateReferences 校验交易关联的类目和支付渠道。
func (c *LedgerTransactionCase) validateReferences(ctx context.Context, categoryID int64, channelID int64, tenantID int64, userID int64, direction int32) error {
	category, err := c.categoryRepo.Query(ctx).LedgerCategory.WithContext(ctx).Where(c.categoryRepo.Query(ctx).LedgerCategory.ID.Eq(categoryID), c.categoryRepo.Query(ctx).LedgerCategory.TenantID.Eq(tenantID)).First()
	if err != nil {
		return errorsx.InvalidArgument("记账类目不存在").WithCause(err)
	}
	if category.Status != ledgerStatusActive || (category.OwnerType == ledgerOwnerTypeUser && category.CreatedBy != userID) || category.OwnerType != ledgerOwnerTypeSystem && category.OwnerType != ledgerOwnerTypeUser || category.Direction != direction {
		return errorsx.InvalidArgument("记账类目不可用")
	}
	if channelID > 0 {
		channelQuery := c.channelRepo.Query(ctx).LedgerPaymentChannel
		channel, channelErr := channelQuery.WithContext(ctx).Where(channelQuery.ID.Eq(channelID), channelQuery.TenantID.Eq(tenantID)).First()
		if channelErr != nil {
			return errorsx.InvalidArgument("支付渠道不存在").WithCause(channelErr)
		}
		if channel.Status != ledgerStatusActive || (channel.OwnerType == ledgerOwnerTypeUser && channel.CreatedBy != userID) || channel.OwnerType != ledgerOwnerTypeSystem && channel.OwnerType != ledgerOwnerTypeUser {
			return errorsx.InvalidArgument("支付渠道不可用")
		}
	}
	return nil
}

// categoryInfo 查询交易类目展示信息，保留已软删除的历史引用。
func (c *LedgerTransactionCase) categoryInfo(ctx context.Context, categoryID int64, tenantID int64) (string, string, error) {
	query := c.categoryRepo.Query(ctx).LedgerCategory
	item, err := query.WithContext(ctx).Unscoped().Where(query.ID.Eq(categoryID), query.TenantID.Eq(tenantID)).First()
	if err != nil {
		return "", "", err
	}
	return item.Name, item.Icon, nil
}

// channelInfo 查询交易支付渠道展示信息，保留已软删除的历史引用。
func (c *LedgerTransactionCase) channelInfo(ctx context.Context, channelID int64, tenantID int64) (string, error) {
	if channelID <= 0 {
		return "", nil
	}
	query := c.channelRepo.Query(ctx).LedgerPaymentChannel
	item, err := query.WithContext(ctx).Unscoped().Where(query.ID.Eq(channelID), query.TenantID.Eq(tenantID)).First()
	if err != nil {
		return "", err
	}
	return item.Name, nil
}

// toTransactionListItem 查询单笔交易写入后的展示信息，本人的流水不附带归属人昵称。
func (c *LedgerTransactionCase) toTransactionListItem(ctx context.Context, item *models.LedgerTransaction, editable bool) (*appv1.LedgerTransactionListItem, error) {
	categoryName, categoryIcon, err := c.categoryInfo(ctx, item.CategoryID, item.TenantID)
	if err != nil {
		return nil, err
	}
	var channelName string
	channelName, err = c.channelInfo(ctx, item.PaymentChannelID, item.TenantID)
	if err != nil {
		return nil, err
	}
	return ledgerTransactionListItem(item, categoryName, categoryIcon, channelName, editable, ""), nil
}

// appendHistory 追加交易历史快照。
func (c *LedgerTransactionCase) appendHistory(ctx context.Context, item *models.LedgerTransaction, action int32, beforeSnapshot string, afterSnapshot string, reason string) error {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return err
	}
	history := &models.LedgerTransactionHistory{TenantID: item.TenantID, TransactionID: item.ID, Action: action, BeforeSnapshot: beforeSnapshot, AfterSnapshot: afterSnapshot, ChangedBy: authInfo.UserId, ChangedAt: timeNow(), ChangeReason: reason, CreatedAt: timeNow()}
	return c.historyRepo.Create(ctx, history)
}

// ledgerTransactionLabels 按已授权的记录回查同租户类目和渠道，保留已软删除的历史引用。
func ledgerTransactionLabels(ctx context.Context, q *ledgerquery.Query, tenantID int64, categoryIDs, channelIDs []int64) (map[int64]*models.LedgerCategory, map[int64]string, error) {
	categories := make(map[int64]*models.LedgerCategory)
	channels := make(map[int64]string)
	var err error
	if len(categoryIDs) > 0 {
		category := q.LedgerCategory
		var rows []*models.LedgerCategory
		rows, err = category.WithContext(ctx).Unscoped().Select(category.ID, category.Name, category.Icon).Where(category.TenantID.Eq(tenantID), category.ID.In(categoryIDs...)).Find()
		if err != nil {
			return nil, nil, err
		}
		for _, row := range rows {
			categories[row.ID] = row
		}
		for _, id := range categoryIDs {
			if categories[id] == nil {
				return nil, nil, gorm.ErrRecordNotFound
			}
		}
	}
	if len(channelIDs) > 0 {
		channel := q.LedgerPaymentChannel
		var rows []*models.LedgerPaymentChannel
		rows, err = channel.WithContext(ctx).Unscoped().Select(channel.ID, channel.Name).Where(channel.TenantID.Eq(tenantID), channel.ID.In(channelIDs...)).Find()
		if err != nil {
			return nil, nil, err
		}
		for _, row := range rows {
			channels[row.ID] = row.Name
		}
	}
	return categories, channels, nil
}

// ledgerOwnerNames 返回非本人流水的归属人昵称；本人的流水由客户端结合 editable 展示，缺少昵称时留空。
func ledgerOwnerNames(ctx context.Context, members *data.LedgerFamilyMemberRepository, items []*models.LedgerTransaction, userID, tenantID int64) (map[int64]string, error) {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		if item.CreatedBy != userID {
			ids = append(ids, item.CreatedBy)
		}
	}
	slices.Sort(ids)
	return familyDisplayNames(ctx, members, tenantID, slices.Compact(ids))
}

// ledgerTransactionListItem 使用已加载的类目和渠道信息组装交易列表项。
func ledgerTransactionListItem(item *models.LedgerTransaction, categoryName, categoryIcon, channelName string, editable bool, ownerName string) *appv1.LedgerTransactionListItem {
	return &appv1.LedgerTransactionListItem{
		Id: item.ID, Direction: appv1.LedgerTransactionDirection(item.Direction),
		CategoryId: item.CategoryID, CategoryName: categoryName, CategoryIcon: categoryIcon,
		PaymentChannelId: item.PaymentChannelID, PaymentChannelName: channelName,
		Amount: item.Amount, OccurredAt: formatLedgerTime(item.CreatedAt),
		OwnerName: ownerName, Editable: editable, HasAttachment: len(decodeLedgerAttachments(item.AttachmentPaths)) > 0,
	}
}

// newTransactionCreateHistory 为已入库的手动记账或固定支出生成创建快照。
func newTransactionCreateHistory(item *models.LedgerTransaction, now time.Time) (*models.LedgerTransactionHistory, error) {
	afterSnapshot, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	return &models.LedgerTransactionHistory{
		TenantID:       item.TenantID,
		TransactionID:  item.ID,
		Action:         1,
		BeforeSnapshot: "{}",
		AfterSnapshot:  string(afterSnapshot),
		ChangedBy:      item.CreatedBy,
		ChangedAt:      now,
		CreatedAt:      now,
	}, nil
}

// ledgerServiceContext 构建豁免角色数据范围的上下文。
// 移动端各 Case 已按用户、归属类型和家庭关系显式校验数据归属，"仅本人"范围会把系统类目、支付渠道和家庭成员的数据误过滤为不存在。
func ledgerServiceContext(ctx context.Context, authInfo *authdata.UserTokenPayload) context.Context {
	serviceAuthInfo := *authInfo
	serviceAuthInfo.DataScope = kitgorm.DataScopeAll
	return engine.ContextWithAuthClaims(ctx, serviceAuthInfo.MakeAuthClaims())
}

// timeNow 返回当前时间，便于测试替换。
func timeNow() time.Time { return time.Now() }

// parseLedgerPage 校验流水、修改历史及固定支出的偏移量游标，预留下一页计算空间。
func parseLedgerPage(token string, size int32) (int, int, error) {
	if size <= 0 || size > 100 {
		size = 100
	}
	if token == "" {
		return 0, int(size), nil
	}
	offset, err := strconv.Atoi(token)
	if err != nil || offset < 0 || offset > math.MaxInt-int(size) {
		return 0, 0, errorsx.InvalidArgument("分页游标无效")
	}
	return offset, int(size), nil
}

// parseLedgerDateRange 将含首尾的日期范围转换为本地时间的左闭右开区间，未指定时按月查询。
func parseLedgerDateRange(month, startDate, endDate string) (time.Time, time.Time, error) {
	if startDate == "" && endDate == "" {
		return parseLedgerMonth(month)
	}
	if startDate == "" || endDate == "" {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("起始日期和结束日期必须同时填写")
	}
	start, err := time.ParseInLocation(time.DateOnly, startDate, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("起始日期格式无效")
	}
	var end time.Time
	end, err = time.ParseInLocation(time.DateOnly, endDate, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("结束日期格式无效")
	}
	if end.Before(start) || !end.Before(start.AddDate(1, 0, 0)) {
		return time.Time{}, time.Time{}, errorsx.InvalidArgument("结束日期不得早于起始日期，日期范围最多一年")
	}
	return start, end.AddDate(0, 0, 1), nil
}

// parseLedgerDateTime 解析移动端提交的日期或 RFC3339 时间。
func parseLedgerDateTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, errorsx.InvalidArgument("时间不能为空")
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		return parsed, nil
	}
	parsed, err = time.ParseInLocation("2006-01-02", value, time.Local)
	if err != nil {
		return time.Time{}, errorsx.InvalidArgument("时间格式无效")
	}
	return parsed, nil
}

// ledgerTransactionVisibleInFamily 判断交易是否处于成员授权日期范围内。
func ledgerTransactionVisibleInFamily(transactionTime time.Time, member *models.LedgerFamilyMember) bool {
	if member.VisibleFrom != nil && transactionTime.Before(*member.VisibleFrom) {
		return false
	}
	if member.VisibleUntil != nil && transactionTime.After(member.VisibleUntil.AddDate(0, 0, 1)) {
		return false
	}
	return true
}

// encodeLedgerAttachments 编码附件路径数组。
func encodeLedgerAttachments(paths []string) (string, error) {
	if paths == nil {
		paths = []string{}
	}
	data, err := json.Marshal(paths)
	if err != nil {
		return "", errorsx.InvalidArgument("附件格式无效").WithCause(err)
	}
	return string(data), nil
}

// decodeLedgerAttachments 解码附件路径数组。
func decodeLedgerAttachments(value string) []string {
	if value == "" {
		return []string{}
	}
	var paths []string
	if err := json.Unmarshal([]byte(value), &paths); err != nil {
		return []string{}
	}
	return paths
}

// formatLedgerTime 格式化接口时间。
func formatLedgerTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

// formatLedgerDate 格式化接口日期。
func formatLedgerDate(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02")
}
