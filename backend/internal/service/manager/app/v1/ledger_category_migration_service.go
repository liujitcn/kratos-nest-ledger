package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerCategoryMigrationService 移动端类目迁移服务。
type LedgerCategoryMigrationService struct {
	appv1.UnimplementedLedgerCategoryMigrationServiceServer
	ledgerCategoryMigrationCase *bizapp.LedgerCategoryMigrationCase
}

// NewLedgerCategoryMigrationService 创建移动端类目迁移服务。
func NewLedgerCategoryMigrationService(ledgerCategoryMigrationCase *bizapp.LedgerCategoryMigrationCase) *LedgerCategoryMigrationService {
	return &LedgerCategoryMigrationService{ledgerCategoryMigrationCase: ledgerCategoryMigrationCase}
}

// CreateMigration 创建类目迁移批次。
func (s *LedgerCategoryMigrationService) CreateMigration(ctx context.Context, req *appv1.CreateLedgerCategoryMigrationRequest) (*appv1.CreateLedgerCategoryMigrationResponse, error) {
	result, err := s.ledgerCategoryMigrationCase.CreateMigration(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreateMigration %v", err))
		return nil, errorsx.WrapInternal(err, "创建类目迁移失败")
	}
	return result, nil
}

// GetMigration 查询类目迁移批次。
func (s *LedgerCategoryMigrationService) GetMigration(ctx context.Context, req *appv1.GetLedgerCategoryMigrationRequest) (*appv1.GetLedgerCategoryMigrationResponse, error) {
	result, err := s.ledgerCategoryMigrationCase.GetMigration(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetMigration %v", err))
		return nil, errorsx.WrapInternal(err, "查询类目迁移失败")
	}
	return result, nil
}
