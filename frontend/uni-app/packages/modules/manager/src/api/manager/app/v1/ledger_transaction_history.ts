import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  ListLedgerTransactionHistoriesRequest,
  ListLedgerTransactionHistoriesResponse,
  LedgerTransactionHistoryService,
} from '../../../../rpc/manager/app/v1/ledger_transaction_history'

const URL = '/v1/app/ledger/transactions'

/** 移动端交易历史服务。 */
export class LedgerTransactionHistoryServiceImpl implements LedgerTransactionHistoryService {
  /** 查询交易修改历史。 */
  ListHistories(
    request: ListLedgerTransactionHistoriesRequest,
  ): Promise<ListLedgerTransactionHistoriesResponse> {
    return http<ListLedgerTransactionHistoriesResponse>({
      url: `${URL}/${request.transaction_id}/histories`,
      method: 'GET',
      data: { page_size: request.page_size, page_token: request.page_token },
    })
  }
}

/** 移动端交易历史服务实例。 */
export const defLedgerTransactionHistoryService = new LedgerTransactionHistoryServiceImpl()
