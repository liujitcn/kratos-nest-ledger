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

// LedgerPaymentChannelService 是系统支付渠道管理服务。
type LedgerPaymentChannelService struct {
	adminv1.UnimplementedLedgerPaymentChannelServiceServer
	channelCase *admin.LedgerPaymentChannelCase
}

// NewLedgerPaymentChannelService 创建系统支付渠道管理服务。
func NewLedgerPaymentChannelService(channelCase *admin.LedgerPaymentChannelCase) *LedgerPaymentChannelService {
	return &LedgerPaymentChannelService{channelCase: channelCase}
}

// PageLedgerPaymentChannel 分页查询系统支付渠道。
func (s *LedgerPaymentChannelService) PageLedgerPaymentChannel(ctx context.Context, req *adminv1.PageLedgerPaymentChannelRequest) (*adminv1.PageLedgerPaymentChannelResponse, error) {
	result, err := s.channelCase.PageLedgerPaymentChannel(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PageLedgerPaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "查询系统支付渠道分页列表失败")
	}
	return result, nil
}

// GetLedgerPaymentChannel 查询系统支付渠道详情。
func (s *LedgerPaymentChannelService) GetLedgerPaymentChannel(ctx context.Context, req *adminv1.GetLedgerPaymentChannelRequest) (*adminv1.LedgerPaymentChannel, error) {
	result, err := s.channelCase.GetLedgerPaymentChannel(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("GetLedgerPaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "查询系统支付渠道失败")
	}
	return result, nil
}

// CreateLedgerPaymentChannel 创建系统支付渠道。
func (s *LedgerPaymentChannelService) CreateLedgerPaymentChannel(ctx context.Context, req *adminv1.CreateLedgerPaymentChannelRequest) (*adminv1.LedgerPaymentChannel, error) {
	result, err := s.channelCase.CreateLedgerPaymentChannel(ctx, req.GetPaymentChannel())
	if err != nil {
		log.Error(fmt.Sprintf("CreateLedgerPaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "创建系统支付渠道失败")
	}
	return result, nil
}

// UpdateLedgerPaymentChannel 更新系统支付渠道。
func (s *LedgerPaymentChannelService) UpdateLedgerPaymentChannel(ctx context.Context, req *adminv1.UpdateLedgerPaymentChannelRequest) (*adminv1.LedgerPaymentChannel, error) {
	result, err := s.channelCase.UpdateLedgerPaymentChannel(ctx, req.GetPaymentChannel())
	if err != nil {
		log.Error(fmt.Sprintf("UpdateLedgerPaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "更新系统支付渠道失败")
	}
	return result, nil
}

// DeleteLedgerPaymentChannel 删除系统支付渠道。
func (s *LedgerPaymentChannelService) DeleteLedgerPaymentChannel(ctx context.Context, req *adminv1.DeleteLedgerPaymentChannelRequest) (*emptypb.Empty, error) {
	err := s.channelCase.DeleteLedgerPaymentChannel(ctx, req.GetId())
	if err != nil {
		log.Error(fmt.Sprintf("DeleteLedgerPaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "删除系统支付渠道失败")
	}
	return new(emptypb.Empty), nil
}

// SetLedgerPaymentChannelStatus 设置系统支付渠道状态。
func (s *LedgerPaymentChannelService) SetLedgerPaymentChannelStatus(ctx context.Context, req *adminv1.SetLedgerPaymentChannelStatusRequest) (*adminv1.LedgerPaymentChannel, error) {
	result, err := s.channelCase.SetLedgerPaymentChannelStatus(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("SetLedgerPaymentChannelStatus %v", err))
		return nil, errorsx.WrapInternal(err, "设置系统支付渠道状态失败")
	}
	return result, nil
}
