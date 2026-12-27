package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerPaymentChannelService 移动端支付渠道服务。
type LedgerPaymentChannelService struct {
	appv1.UnimplementedLedgerPaymentChannelServiceServer
	ledgerPaymentChannelCase *bizapp.LedgerPaymentChannelCase
}

// NewLedgerPaymentChannelService 创建移动端支付渠道服务。
func NewLedgerPaymentChannelService(ledgerPaymentChannelCase *bizapp.LedgerPaymentChannelCase) *LedgerPaymentChannelService {
	return &LedgerPaymentChannelService{ledgerPaymentChannelCase: ledgerPaymentChannelCase}
}

// ListPaymentChannels 查询可用支付渠道。
func (s *LedgerPaymentChannelService) ListPaymentChannels(ctx context.Context, req *appv1.ListLedgerPaymentChannelsRequest) (*appv1.ListLedgerPaymentChannelsResponse, error) {
	result, err := s.ledgerPaymentChannelCase.ListPaymentChannels(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListPaymentChannels %v", err))
		return nil, errorsx.WrapInternal(err, "查询支付渠道失败")
	}
	return result, nil
}

// CreatePaymentChannel 创建自定义支付渠道。
func (s *LedgerPaymentChannelService) CreatePaymentChannel(ctx context.Context, req *appv1.CreateLedgerPaymentChannelRequest) (*appv1.CreateLedgerPaymentChannelResponse, error) {
	result, err := s.ledgerPaymentChannelCase.CreatePaymentChannel(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreatePaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "创建支付渠道失败")
	}
	return result, nil
}

// UpdatePaymentChannel 更新自定义支付渠道。
func (s *LedgerPaymentChannelService) UpdatePaymentChannel(ctx context.Context, req *appv1.UpdateLedgerPaymentChannelRequest) (*appv1.UpdateLedgerPaymentChannelResponse, error) {
	result, err := s.ledgerPaymentChannelCase.UpdatePaymentChannel(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("UpdatePaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "更新支付渠道失败")
	}
	return result, nil
}

// DeletePaymentChannel 删除自定义支付渠道。
func (s *LedgerPaymentChannelService) DeletePaymentChannel(ctx context.Context, req *appv1.DeleteLedgerPaymentChannelRequest) (*appv1.DeleteLedgerPaymentChannelResponse, error) {
	err := s.ledgerPaymentChannelCase.DeletePaymentChannel(ctx, req.GetPaymentChannelId())
	if err != nil {
		log.Error(fmt.Sprintf("DeletePaymentChannel %v", err))
		return nil, errorsx.WrapInternal(err, "删除支付渠道失败")
	}
	return new(appv1.DeleteLedgerPaymentChannelResponse), nil
}
