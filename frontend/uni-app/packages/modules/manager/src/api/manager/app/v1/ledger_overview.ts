import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  GetLedgerOverviewRequest,
  GetLedgerOverviewResponse,
  LedgerOverviewService,
} from '../../../../rpc/manager/app/v1/ledger_overview'

const URL = '/v1/app/ledger/overview'

/** 移动端账单首页聚合服务。 */
export class LedgerOverviewServiceImpl implements LedgerOverviewService {
  /** 查询账单首页月度概览。 */
  GetOverview(request: GetLedgerOverviewRequest): Promise<GetLedgerOverviewResponse> {
    return http<GetLedgerOverviewResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }
}

/** 移动端账单首页聚合服务实例。 */
export const defLedgerOverviewService = new LedgerOverviewServiceImpl()
