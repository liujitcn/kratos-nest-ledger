import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  GetLedgerStatisticsRequest,
  GetLedgerStatisticsResponse,
  LedgerStatisticsService,
} from '../../../../rpc/manager/app/v1/ledger_statistics'

const URL = '/v1/app/ledger/statistics'

/** 移动端账单统计服务。 */
export class LedgerStatisticsServiceImpl implements LedgerStatisticsService {
  /** 查询自然月或指定日期范围内的账单统计。 */
  GetStatistics(request: GetLedgerStatisticsRequest): Promise<GetLedgerStatisticsResponse> {
    return http<GetLedgerStatisticsResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }
}

/** 移动端账单统计服务实例。 */
export const defLedgerStatisticsService = new LedgerStatisticsServiceImpl()
