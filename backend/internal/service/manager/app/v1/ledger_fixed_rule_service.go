package v1

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v3/log"
	"github.com/liujitcn/kratos-core/errorsx"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	bizapp "github.com/liujitcn/kratos-nest-ledger/backend/internal/biz/manager/app"
)

// LedgerFixedRuleService 移动端固定支出规则服务。
type LedgerFixedRuleService struct {
	appv1.UnimplementedLedgerFixedRuleServiceServer
	ledgerFixedRuleCase *bizapp.LedgerFixedRuleCase
}

// NewLedgerFixedRuleService 创建移动端固定支出规则服务。
func NewLedgerFixedRuleService(ledgerFixedRuleCase *bizapp.LedgerFixedRuleCase) *LedgerFixedRuleService {
	return &LedgerFixedRuleService{ledgerFixedRuleCase: ledgerFixedRuleCase}
}

// ListRules 查询固定支出规则。
func (s *LedgerFixedRuleService) ListRules(ctx context.Context, req *appv1.ListLedgerFixedRulesRequest) (*appv1.ListLedgerFixedRulesResponse, error) {
	result, err := s.ledgerFixedRuleCase.ListRules(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("ListRules %v", err))
		return nil, errorsx.WrapInternal(err, "查询固定支出规则失败")
	}
	return result, nil
}

// GetRule 查询固定支出规则详情。
func (s *LedgerFixedRuleService) GetRule(ctx context.Context, req *appv1.GetLedgerFixedRuleRequest) (*appv1.GetLedgerFixedRuleResponse, error) {
	result, err := s.ledgerFixedRuleCase.GetRule(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("GetRule %v", err))
		return nil, errorsx.WrapInternal(err, "查询固定支出规则详情失败")
	}
	return result, nil
}

// CreateRule 创建固定支出规则。
func (s *LedgerFixedRuleService) CreateRule(ctx context.Context, req *appv1.CreateLedgerFixedRuleRequest) (*appv1.CreateLedgerFixedRuleResponse, error) {
	result, err := s.ledgerFixedRuleCase.CreateRule(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("CreateRule %v", err))
		return nil, errorsx.WrapInternal(err, "创建固定支出规则失败")
	}
	return result, nil
}

// UpdateRule 更新固定支出规则。
func (s *LedgerFixedRuleService) UpdateRule(ctx context.Context, req *appv1.UpdateLedgerFixedRuleRequest) (*appv1.UpdateLedgerFixedRuleResponse, error) {
	result, err := s.ledgerFixedRuleCase.UpdateRule(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("UpdateRule %v", err))
		return nil, errorsx.WrapInternal(err, "更新固定支出规则失败")
	}
	return result, nil
}

// DeleteRule 删除固定支出规则。
func (s *LedgerFixedRuleService) DeleteRule(ctx context.Context, req *appv1.DeleteLedgerFixedRuleRequest) (*appv1.DeleteLedgerFixedRuleResponse, error) {
	err := s.ledgerFixedRuleCase.DeleteRule(ctx, req.GetRuleId())
	if err != nil {
		log.Error(fmt.Sprintf("DeleteRule %v", err))
		return nil, errorsx.WrapInternal(err, "删除固定支出规则失败")
	}
	return new(appv1.DeleteLedgerFixedRuleResponse), nil
}

// SetRuleStatus 设置固定支出规则状态。
func (s *LedgerFixedRuleService) SetRuleStatus(ctx context.Context, req *appv1.SetLedgerFixedRuleStatusRequest) (*appv1.SetLedgerFixedRuleStatusResponse, error) {
	result, err := s.ledgerFixedRuleCase.SetRuleStatus(ctx, req)
	if err != nil {
		log.Error(fmt.Sprintf("SetRuleStatus %v", err))
		return nil, errorsx.WrapInternal(err, "设置固定支出规则状态失败")
	}
	return result, nil
}
