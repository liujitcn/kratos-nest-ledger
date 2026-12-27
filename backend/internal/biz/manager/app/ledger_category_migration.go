package app

import (
	"context"
	"errors"
	"slices"

	"github.com/liujitcn/kratos-core/biz"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/data"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/data/gen/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LedgerCategoryMigrationCase 负责类目迁移批次业务。
type LedgerCategoryMigrationCase struct {
	*biz.BaseCase
	tx              data.Transaction
	migrationRepo   *data.LedgerCategoryMigrationRepository
	itemRepo        *data.LedgerCategoryMigrationItemRepository
	categoryRepo    *data.LedgerCategoryRepository
	transactionRepo *data.LedgerTransactionRepository
}

// NewLedgerCategoryMigrationCase 创建类目迁移业务实例。
func NewLedgerCategoryMigrationCase(baseCase *biz.BaseCase, tx data.Transaction, migrationRepo *data.LedgerCategoryMigrationRepository, itemRepo *data.LedgerCategoryMigrationItemRepository, categoryRepo *data.LedgerCategoryRepository, transactionRepo *data.LedgerTransactionRepository) *LedgerCategoryMigrationCase {
	return &LedgerCategoryMigrationCase{BaseCase: baseCase, tx: tx, migrationRepo: migrationRepo, itemRepo: itemRepo, categoryRepo: categoryRepo, transactionRepo: transactionRepo}
}

// CreateMigration 创建并执行类目迁移批次。
func (c *LedgerCategoryMigrationCase) CreateMigration(ctx context.Context, req *appv1.CreateLedgerCategoryMigrationRequest) (*appv1.CreateLedgerCategoryMigrationResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	dataValue := req.GetMigration()
	if dataValue == nil || dataValue.GetSourceCategoryId() <= 0 || dataValue.GetTargetCategoryId() <= 0 || dataValue.GetSourceCategoryId() == dataValue.GetTargetCategoryId() || dataValue.GetRequestId() == "" {
		return nil, errorsx.InvalidArgument("类目迁移参数无效")
	}
	selected := dataValue.GetMode() == appv1.LedgerCategoryMigrationMode_LEDGER_CATEGORY_MIGRATION_MODE_SELECTED
	if selected && len(dataValue.GetTransactionIds()) == 0 {
		return nil, errorsx.InvalidArgument("请至少选择一笔交易")
	}
	if !selected && dataValue.GetMode() != appv1.LedgerCategoryMigrationMode_LEDGER_CATEGORY_MIGRATION_MODE_ALL {
		return nil, errorsx.InvalidArgument("类目迁移范围无效")
	}
	query := c.migrationRepo.Query(ctx).LedgerCategoryMigration
	var existing *models.LedgerCategoryMigration
	existing, err = query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.UserID.Eq(authInfo.UserId), query.RequestID.Eq(dataValue.GetRequestId())).First()
	if err == nil {
		return &appv1.CreateLedgerCategoryMigrationResponse{MigrationId: existing.ID, Status: existing.Status, TotalCount: existing.RequestedCount, SuccessCount: existing.SuccessCount, FailedCount: existing.FailedCount}, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	var source, target *models.LedgerCategory
	source, err = c.categoryRepo.FindByID(ctx, dataValue.GetSourceCategoryId())
	if err != nil {
		return nil, err
	}
	if source.TenantID != authInfo.TenantId || source.OwnerType == ledgerOwnerTypeUser && source.CreatedBy != authInfo.UserId {
		return nil, errorsx.InvalidArgument("源类目不可用")
	}
	target, err = c.categoryRepo.FindByID(ctx, dataValue.GetTargetCategoryId())
	if err != nil {
		return nil, err
	}
	if target.TenantID != authInfo.TenantId || target.OwnerType == ledgerOwnerTypeUser && target.CreatedBy != authInfo.UserId || target.Direction != source.Direction || target.Status != ledgerStatusActive {
		return nil, errorsx.InvalidArgument("目标类目不可用")
	}
	now := timeNow()
	migration := &models.LedgerCategoryMigration{
		TenantID: authInfo.TenantId, UserID: authInfo.UserId, SourceCategoryID: source.ID, TargetCategoryID: target.ID,
		Mode: int32(dataValue.GetMode()), Status: 2, RequestID: dataValue.GetRequestId(),
		CreatedBy: authInfo.UserId, UpdatedBy: authInfo.UserId, CreatedAt: now, UpdatedAt: now,
	}
	err = c.tx.Transaction(ctx, func(ctx context.Context) error {
		q := c.transactionRepo.Query(ctx).LedgerTransaction
		rows := q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.CreatedBy.Eq(authInfo.UserId), q.CategoryID.Eq(source.ID))
		if selected {
			rows = rows.Where(q.ID.In(dataValue.GetTransactionIds()...))
		}
		var items []*models.LedgerTransaction
		items, err = rows.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Select(q.ID).Order(q.ID).Find()
		if err != nil {
			return err
		}
		if len(items) == 0 {
			return errorsx.InvalidArgument("没有可迁移的交易")
		}
		// 批次、流水和明细同时提交，失败时全部回滚。
		migration.RequestedCount = int32(len(items))
		migration.SuccessCount = migration.RequestedCount
		if err = c.migrationRepo.Create(ctx, migration); err != nil {
			return err
		}
		detail := c.itemRepo.Query(ctx).LedgerCategoryMigrationItem
		const batchSize = 200
		for batch := range slices.Chunk(items, batchSize) {
			ids := make([]int64, 0, len(batch))
			details := make([]*models.LedgerCategoryMigrationItem, 0, len(batch))
			for _, item := range batch {
				ids = append(ids, item.ID)
				details = append(details, &models.LedgerCategoryMigrationItem{
					TenantID: authInfo.TenantId, MigrationID: migration.ID, TransactionID: item.ID,
					FromCategoryID: source.ID, ToCategoryID: target.ID, Status: 1, CreatedAt: now,
				})
			}
			_, err = q.WithContext(ctx).Where(q.TenantID.Eq(authInfo.TenantId), q.CreatedBy.Eq(authInfo.UserId), q.ID.In(ids...)).
				UpdateSimple(q.CategoryID.Value(target.ID), q.UpdatedBy.Value(authInfo.UserId), q.UpdatedAt.Value(now))
			if err != nil {
				return err
			}
			if err = detail.WithContext(ctx).Create(details...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &appv1.CreateLedgerCategoryMigrationResponse{MigrationId: migration.ID, Status: migration.Status, TotalCount: migration.RequestedCount, SuccessCount: migration.SuccessCount, FailedCount: migration.FailedCount}, nil
}

// GetMigration 查询当前用户的类目迁移批次。
func (c *LedgerCategoryMigrationCase) GetMigration(ctx context.Context, req *appv1.GetLedgerCategoryMigrationRequest) (*appv1.GetLedgerCategoryMigrationResponse, error) {
	authInfo, err := c.GetAuthInfo(ctx)
	if err != nil {
		return nil, err
	}
	ctx = ledgerServiceContext(ctx, authInfo)
	var item *models.LedgerCategoryMigration
	item, err = c.migrationRepo.FindByID(ctx, req.GetMigrationId())
	if err != nil {
		return nil, err
	}
	if item.TenantID != authInfo.TenantId || item.UserID != authInfo.UserId {
		return nil, errorsx.PermissionDenied("无权查看该迁移批次")
	}
	query := c.itemRepo.Query(ctx).LedgerCategoryMigrationItem
	var details []*models.LedgerCategoryMigrationItem
	details, err = query.WithContext(ctx).Where(query.TenantID.Eq(authInfo.TenantId), query.MigrationID.Eq(item.ID)).Order(query.ID).Find()
	if err != nil {
		return nil, err
	}
	response := &appv1.GetLedgerCategoryMigrationResponse{MigrationId: item.ID, SourceCategoryId: item.SourceCategoryID, TargetCategoryId: item.TargetCategoryID, Mode: item.Mode, Status: item.Status, TotalCount: item.RequestedCount, SuccessCount: item.SuccessCount, FailedCount: item.FailedCount}
	for _, detail := range details {
		response.Items = append(response.Items, &appv1.LedgerCategoryMigrationItemResult{TransactionId: detail.TransactionID, Status: detail.Status, ErrorMessage: detail.ErrorMessage})
	}
	return response, nil
}
