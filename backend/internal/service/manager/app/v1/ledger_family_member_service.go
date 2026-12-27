package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerFamilyMemberService 移动端家庭成员服务。
type LedgerFamilyMemberService struct {
	appv1.UnimplementedLedgerFamilyMemberServiceServer
	ledgerFamilyMemberCase *bizapp.LedgerFamilyMemberCase
}

// NewLedgerFamilyMemberService 创建移动端家庭成员服务。
func NewLedgerFamilyMemberService(ledgerFamilyMemberCase *bizapp.LedgerFamilyMemberCase) *LedgerFamilyMemberService {
	return &LedgerFamilyMemberService{ledgerFamilyMemberCase: ledgerFamilyMemberCase}
}

// ListMembers 查询家庭成员。
func (s *LedgerFamilyMemberService) ListMembers(ctx context.Context, req *appv1.ListLedgerFamilyMembersRequest) (*appv1.ListLedgerFamilyMembersResponse, error) {
	result, err := s.ledgerFamilyMemberCase.ListMembers(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListMembers %v", err))
		return nil, errorsx.WrapInternal(err, "查询家庭成员失败")
	}
	return result, nil
}

// ApplyFamily 申请加入家庭。
func (s *LedgerFamilyMemberService) ApplyFamily(ctx context.Context, req *appv1.ApplyFamilyRequest) (*appv1.ApplyFamilyResponse, error) {
	result, err := s.ledgerFamilyMemberCase.ApplyFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ApplyFamily %v", err))
		return nil, errorsx.WrapInternal(err, "申请加入家庭失败")
	}
	return result, nil
}

// ReviewApplication 审批加入家庭申请。
func (s *LedgerFamilyMemberService) ReviewApplication(ctx context.Context, req *appv1.ReviewApplicationRequest) (*appv1.ReviewApplicationResponse, error) {
	result, err := s.ledgerFamilyMemberCase.ReviewApplication(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ReviewApplication %v", err))
		return nil, errorsx.WrapInternal(err, "审批加入家庭申请失败")
	}
	return result, nil
}

// WithdrawApplication 撤回加入家庭申请。
func (s *LedgerFamilyMemberService) WithdrawApplication(ctx context.Context, req *appv1.WithdrawApplicationRequest) (*appv1.WithdrawApplicationResponse, error) {
	result, err := s.ledgerFamilyMemberCase.WithdrawApplication(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("WithdrawApplication %v", err))
		return nil, errorsx.WrapInternal(err, "撤回加入家庭申请失败")
	}
	return result, nil
}

// RemoveMember 移除家庭成员。
func (s *LedgerFamilyMemberService) RemoveMember(ctx context.Context, req *appv1.RemoveMemberRequest) (*appv1.RemoveMemberResponse, error) {
	result, err := s.ledgerFamilyMemberCase.RemoveMember(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("RemoveMember %v", err))
		return nil, errorsx.WrapInternal(err, "移除家庭成员失败")
	}
	return result, nil
}

// LeaveFamily 退出家庭。
func (s *LedgerFamilyMemberService) LeaveFamily(ctx context.Context, req *appv1.LeaveLedgerFamilyRequest) (*appv1.LeaveLedgerFamilyResponse, error) {
	result, err := s.ledgerFamilyMemberCase.LeaveFamily(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("LeaveFamily %v", err))
		return nil, errorsx.WrapInternal(err, "退出家庭失败")
	}
	return result, nil
}
