package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerFamilyService 移动端家庭基础信息服务。
type LedgerFamilyService struct {
	appv1.UnimplementedLedgerFamilyServiceServer
	ledgerFamilyCase *bizapp.LedgerFamilyCase
}

// NewLedgerFamilyService 创建移动端家庭基础信息服务。
func NewLedgerFamilyService(ledgerFamilyCase *bizapp.LedgerFamilyCase) *LedgerFamilyService {
	return &LedgerFamilyService{ledgerFamilyCase: ledgerFamilyCase}
}

// GetFamily 查询当前家庭。
func (s *LedgerFamilyService) GetFamily(ctx context.Context, req *appv1.GetLedgerFamilyRequest) (*appv1.GetLedgerFamilyResponse, error) {
	result, err := s.ledgerFamilyCase.GetFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetFamily %v", err))
		return nil, errorsx.WrapInternal(err, "查询家庭失败")
	}
	return result, nil
}

// CreateFamily 创建家庭。
func (s *LedgerFamilyService) CreateFamily(ctx context.Context, req *appv1.CreateLedgerFamilyRequest) (*appv1.CreateLedgerFamilyResponse, error) {
	result, err := s.ledgerFamilyCase.CreateFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreateFamily %v", err))
		return nil, errorsx.WrapInternal(err, "创建家庭失败")
	}
	return result, nil
}

// RenameFamily 修改家庭名称。
func (s *LedgerFamilyService) RenameFamily(ctx context.Context, req *appv1.RenameLedgerFamilyRequest) (*appv1.RenameLedgerFamilyResponse, error) {
	result, err := s.ledgerFamilyCase.RenameFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("RenameFamily %v", err))
		return nil, errorsx.WrapInternal(err, "修改家庭名称失败")
	}
	return result, nil
}

// DissolveFamily 解散家庭。
func (s *LedgerFamilyService) DissolveFamily(ctx context.Context, req *appv1.DissolveLedgerFamilyRequest) (*appv1.DissolveLedgerFamilyResponse, error) {
	result, err := s.ledgerFamilyCase.DissolveFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("DissolveFamily %v", err))
		return nil, errorsx.WrapInternal(err, "解散家庭失败")
	}
	return result, nil
}

// GetInviteQr 获取家庭邀请二维码。
func (s *LedgerFamilyService) GetInviteQr(ctx context.Context, req *appv1.GetInviteQrRequest) (*appv1.GetInviteQrResponse, error) {
	result, err := s.ledgerFamilyCase.GetInviteQr(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetInviteQr %v", err))
		return nil, errorsx.WrapInternal(err, "获取家庭邀请二维码失败")
	}
	return result, nil
}

// PreviewFamily 预览受邀家庭。
func (s *LedgerFamilyService) PreviewFamily(ctx context.Context, req *appv1.PreviewFamilyRequest) (*appv1.PreviewFamilyResponse, error) {
	result, err := s.ledgerFamilyCase.PreviewFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PreviewFamily %v", err))
		return nil, errorsx.WrapInternal(err, "预览受邀家庭失败")
	}
	return result, nil
}
