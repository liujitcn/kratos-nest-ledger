import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerFixedRuleRequest,
  CreateLedgerFixedRuleResponse,
  DeleteLedgerFixedRuleRequest,
  DeleteLedgerFixedRuleResponse,
  GetLedgerFixedRuleRequest,
  GetLedgerFixedRuleResponse,
  ListLedgerFixedRulesRequest,
  ListLedgerFixedRulesResponse,
  SetLedgerFixedRuleStatusRequest,
  SetLedgerFixedRuleStatusResponse,
  UpdateLedgerFixedRuleRequest,
  UpdateLedgerFixedRuleResponse,
  LedgerFixedRuleService,
} from '../../../../rpc/manager/app/v1/ledger_fixed_rule'

const URL = '/v1/app/ledger/fixed-rules'

/** 移动端固定支出规则服务。 */
export class LedgerFixedRuleServiceImpl implements LedgerFixedRuleService {
  /** 查询规则。 */
  ListRules(request: ListLedgerFixedRulesRequest): Promise<ListLedgerFixedRulesResponse> {
    return http<ListLedgerFixedRulesResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 查询规则详情。 */
  GetRule(request: GetLedgerFixedRuleRequest): Promise<GetLedgerFixedRuleResponse> {
    return http<GetLedgerFixedRuleResponse>({
      url: `${URL}/${request.rule_id}`,
      method: 'GET',
    })
  }

  /** 创建规则。 */
  CreateRule(request: CreateLedgerFixedRuleRequest): Promise<CreateLedgerFixedRuleResponse> {
    return http<CreateLedgerFixedRuleResponse>({
      url: URL,
      method: 'POST',
      data: request.rule,
    })
  }

  /** 更新规则。 */
  UpdateRule(request: UpdateLedgerFixedRuleRequest): Promise<UpdateLedgerFixedRuleResponse> {
    return http<UpdateLedgerFixedRuleResponse>({
      url: `${URL}/${request.rule_id}`,
      method: 'PUT',
      data: request.rule,
    })
  }

  /** 删除固定支出规则。 */
  DeleteRule(request: DeleteLedgerFixedRuleRequest): Promise<DeleteLedgerFixedRuleResponse> {
    return http<DeleteLedgerFixedRuleResponse>({
      url: `${URL}/${request.rule_id}`,
      method: 'DELETE',
    })
  }

  /** 设置规则状态。 */
  SetRuleStatus(
    request: SetLedgerFixedRuleStatusRequest,
  ): Promise<SetLedgerFixedRuleStatusResponse> {
    return http<SetLedgerFixedRuleStatusResponse>({
      url: `${URL}/${request.rule_id}/status`,
      method: 'PUT',
      data: request,
    })
  }
}

/** 移动端固定支出规则服务实例。 */
export const defLedgerFixedRuleService = new LedgerFixedRuleServiceImpl()
