package v1

import (
	"context"
	"fmt"

	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"

	"github.com/go-kratos/kratos/v3/log"
)

// LedgerFamilyService 是管理端家庭账本查询服务。
type LedgerFamilyService struct {
	adminv1.UnimplementedLedgerFamilyServiceServer
	familyCase *admin.LedgerFamilyCase
}

// NewLedgerFamilyService 创建管理端家庭账本查询服务。
func NewLedgerFamilyService(familyCase *admin.LedgerFamilyCase) *LedgerFamilyService {
	return &LedgerFamilyService{familyCase: familyCase}
}

// PageLedgerFamily 分页查询管理端家庭账本。
func (s *LedgerFamilyService) PageLedgerFamily(ctx context.Context, req *adminv1.PageLedgerFamilyRequest) (*adminv1.PageLedgerFamilyResponse, error) {
	result, err := s.familyCase.PageLedgerFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PageLedgerFamily %v", err))
		return nil, errorsx.WrapInternal(err, "查询家庭账本分页列表失败")
	}
	return result, nil
}

// GetLedgerFamily 查询管理端家庭账本详情。
func (s *LedgerFamilyService) GetLedgerFamily(ctx context.Context, req *adminv1.GetLedgerFamilyRequest) (*adminv1.LedgerFamily, error) {
	result, err := s.familyCase.GetLedgerFamily(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("GetLedgerFamily %v", err))
		return nil, errorsx.WrapInternal(err, "查询家庭账本详情失败")
	}
	return result, nil
}
