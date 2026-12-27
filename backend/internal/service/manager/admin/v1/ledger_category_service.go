package v1

import (
	"context"
	"fmt"

	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"

	"github.com/go-kratos/kratos/v3/log"
	"google.golang.org/protobuf/types/known/emptypb"
)

// LedgerCategoryService 是系统记账类目管理服务。
type LedgerCategoryService struct {
	adminv1.UnimplementedLedgerCategoryServiceServer
	categoryCase *admin.LedgerCategoryCase
}

// NewLedgerCategoryService 创建系统记账类目管理服务。
func NewLedgerCategoryService(categoryCase *admin.LedgerCategoryCase) *LedgerCategoryService {
	return &LedgerCategoryService{categoryCase: categoryCase}
}

// PageLedgerCategory 分页查询系统记账类目。
func (s *LedgerCategoryService) PageLedgerCategory(ctx context.Context, req *adminv1.PageLedgerCategoryRequest) (*adminv1.PageLedgerCategoryResponse, error) {
	result, err := s.categoryCase.PageLedgerCategory(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PageLedgerCategory %v", err))
		return nil, errorsx.WrapInternal(err, "查询系统记账类目分页列表失败")
	}
	return result, nil
}

// GetLedgerCategory 查询系统记账类目详情。
func (s *LedgerCategoryService) GetLedgerCategory(ctx context.Context, req *adminv1.GetLedgerCategoryRequest) (*adminv1.LedgerCategory, error) {
	result, err := s.categoryCase.GetLedgerCategory(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("GetLedgerCategory %v", err))
		return nil, errorsx.WrapInternal(err, "查询系统记账类目失败")
	}
	return result, nil
}

// CreateLedgerCategory 创建系统记账类目。
func (s *LedgerCategoryService) CreateLedgerCategory(ctx context.Context, req *adminv1.CreateLedgerCategoryRequest) (*adminv1.LedgerCategory, error) {
	result, err := s.categoryCase.CreateLedgerCategory(ctx, req.GetCategory())
	if err != nil {
		log.Error(fmt.Sprintf("CreateLedgerCategory %v", err))
		return nil, errorsx.WrapInternal(err, "创建系统记账类目失败")
	}
	return result, nil
}

// UpdateLedgerCategory 更新系统记账类目。
func (s *LedgerCategoryService) UpdateLedgerCategory(ctx context.Context, req *adminv1.UpdateLedgerCategoryRequest) (*adminv1.LedgerCategory, error) {
	result, err := s.categoryCase.UpdateLedgerCategory(ctx, req.GetCategory())
	if err != nil {
		log.Error(fmt.Sprintf("UpdateLedgerCategory %v", err))
		return nil, errorsx.WrapInternal(err, "更新系统记账类目失败")
	}
	return result, nil
}

// DeleteLedgerCategory 删除系统记账类目。
func (s *LedgerCategoryService) DeleteLedgerCategory(ctx context.Context, req *adminv1.DeleteLedgerCategoryRequest) (*emptypb.Empty, error) {
	err := s.categoryCase.DeleteLedgerCategory(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("DeleteLedgerCategory %v", err))
		return nil, errorsx.WrapInternal(err, "删除系统记账类目失败")
	}
	return new(emptypb.Empty), nil
}

// SetLedgerCategoryStatus 设置系统记账类目状态。
func (s *LedgerCategoryService) SetLedgerCategoryStatus(ctx context.Context, req *adminv1.SetLedgerCategoryStatusRequest) (*adminv1.LedgerCategory, error) {
	result, err := s.categoryCase.SetLedgerCategoryStatus(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("SetLedgerCategoryStatus %v", err))
		return nil, errorsx.WrapInternal(err, "设置系统记账类目状态失败")
	}
	return result, nil
}
