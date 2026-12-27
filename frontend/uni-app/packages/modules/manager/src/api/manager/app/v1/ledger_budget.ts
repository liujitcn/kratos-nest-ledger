import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  GetLedgerBudgetRequest,
  GetLedgerBudgetResponse,
  UpsertLedgerBudgetRequest,
  UpsertLedgerBudgetResponse,
  LedgerBudgetService,
} from '../../../../rpc/manager/app/v1/ledger_budget'

const URL = '/v1/app/ledger/budget'

/** 移动端月度预算服务。 */
export class LedgerBudgetServiceImpl implements LedgerBudgetService {
  /** 查询预算。 */
  GetBudget(request: GetLedgerBudgetRequest): Promise<GetLedgerBudgetResponse> {
    return http<GetLedgerBudgetResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 保存预算。 */
  UpsertBudget(request: UpsertLedgerBudgetRequest): Promise<UpsertLedgerBudgetResponse> {
    return http<UpsertLedgerBudgetResponse>({
      url: URL,
      method: 'PUT',
      data: request.budget,
    })
  }
}

/** 移动端月度预算服务实例。 */
export const defLedgerBudgetService = new LedgerBudgetServiceImpl()
