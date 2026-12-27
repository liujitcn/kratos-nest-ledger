package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerCategoryService 移动端记账类目服务。
type LedgerCategoryService struct {
	appv1.UnimplementedLedgerCategoryServiceServer
	ledgerCategoryCase *bizapp.LedgerCategoryCase
}

// NewLedgerCategoryService 创建移动端记账类目服务。
func NewLedgerCategoryService(ledgerCategoryCase *bizapp.LedgerCategoryCase) *LedgerCategoryService {
	return &LedgerCategoryService{ledgerCategoryCase: ledgerCategoryCase}
}

// ListCategories 查询可用类目。
func (s *LedgerCategoryService) ListCategories(ctx context.Context, req *appv1.ListLedgerCategoriesRequest) (*appv1.ListLedgerCategoriesResponse, error) {
	result, err := s.ledgerCategoryCase.ListCategories(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListCategories %v", err))
		return nil, errorsx.WrapInternal(err, "查询记账类目失败")
	}
	return result, nil
}

// CreateCategory 创建自定义类目。
func (s *LedgerCategoryService) CreateCategory(ctx context.Context, req *appv1.CreateLedgerCategoryRequest) (*appv1.CreateLedgerCategoryResponse, error) {
	result, err := s.ledgerCategoryCase.CreateCategory(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreateCategory %v", err))
		return nil, errorsx.WrapInternal(err, "创建记账类目失败")
	}
	return result, nil
}

// UpdateCategory 更新自定义类目。
func (s *LedgerCategoryService) UpdateCategory(ctx context.Context, req *appv1.UpdateLedgerCategoryRequest) (*appv1.UpdateLedgerCategoryResponse, error) {
	result, err := s.ledgerCategoryCase.UpdateCategory(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("UpdateCategory %v", err))
		return nil, errorsx.WrapInternal(err, "更新记账类目失败")
	}
	return result, nil
}

// DeleteCategory 删除自定义类目。
func (s *LedgerCategoryService) DeleteCategory(ctx context.Context, req *appv1.DeleteLedgerCategoryRequest) (*appv1.DeleteLedgerCategoryResponse, error) {
	err := s.ledgerCategoryCase.DeleteCategory(ctx, req.GetCategoryId())
	if err != nil {
		log.Error(fmt.Sprintf("DeleteCategory %v", err))
		return nil, errorsx.WrapInternal(err, "删除类目失败")
	}
	return new(appv1.DeleteLedgerCategoryResponse), nil
}
