package v1

import (
	"context"
	"fmt"

	"github.com/liujitcn/kratos-core/errorsx"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	"github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/admin"

	"github.com/go-kratos/kratos/v3/log"
)

// LedgerFamilyMemberService 是管理端家庭成员查询服务。
type LedgerFamilyMemberService struct {
	adminv1.UnimplementedLedgerFamilyMemberServiceServer
	memberCase *admin.LedgerFamilyMemberCase
}

// NewLedgerFamilyMemberService 创建管理端家庭成员查询服务。
func NewLedgerFamilyMemberService(memberCase *admin.LedgerFamilyMemberCase) *LedgerFamilyMemberService {
	return &LedgerFamilyMemberService{memberCase: memberCase}
}

// PageLedgerFamilyMember 分页查询管理端家庭成员关系。
func (s *LedgerFamilyMemberService) PageLedgerFamilyMember(ctx context.Context, req *adminv1.PageLedgerFamilyMemberRequest) (*adminv1.PageLedgerFamilyMemberResponse, error) {
	result, err := s.memberCase.PageLedgerFamilyMember(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("PageLedgerFamilyMember %v", err))
		return nil, errorsx.WrapInternal(err, "查询家庭成员分页列表失败")
	}
	return result, nil
}
