import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerTransactionRequest,
  CreateLedgerTransactionResponse,
  DeleteLedgerTransactionRequest,
  DeleteLedgerTransactionResponse,
  GetLedgerTransactionRequest,
  GetLedgerTransactionResponse,
  ListLedgerTransactionsRequest,
  ListLedgerTransactionsResponse,
  UpdateLedgerTransactionRequest,
  UpdateLedgerTransactionResponse,
  LedgerTransactionService,
} from '../../../../rpc/manager/app/v1/ledger_transaction'

const URL = '/v1/app/ledger/transactions'

/** 移动端交易流水服务。 */
export class LedgerTransactionServiceImpl implements LedgerTransactionService {
  /** 查询交易列表。 */
  ListTransactions(
    request: ListLedgerTransactionsRequest,
  ): Promise<ListLedgerTransactionsResponse> {
    return http<ListLedgerTransactionsResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 查询交易详情。 */
  GetTransaction(request: GetLedgerTransactionRequest): Promise<GetLedgerTransactionResponse> {
    return http<GetLedgerTransactionResponse>({
      url: `${URL}/${request.transaction_id}`,
      method: 'GET',
    })
  }

  /** 创建交易。 */
  CreateTransaction(
    request: CreateLedgerTransactionRequest,
  ): Promise<CreateLedgerTransactionResponse> {
    return http<CreateLedgerTransactionResponse>({
      url: URL,
      method: 'POST',
      data: request.transaction,
    })
  }

  /** 更新交易。 */
  UpdateTransaction(
    request: UpdateLedgerTransactionRequest,
  ): Promise<UpdateLedgerTransactionResponse> {
    return http<UpdateLedgerTransactionResponse>({
      url: `${URL}/${request.transaction_id}?change_reason=${encodeURIComponent(request.change_reason)}`,
      method: 'PUT',
      data: request.transaction,
    })
  }

  /** 删除交易。 */
  DeleteTransaction(
    request: DeleteLedgerTransactionRequest,
  ): Promise<DeleteLedgerTransactionResponse> {
    return http<DeleteLedgerTransactionResponse>({
      url: `${URL}/${request.transaction_id}`,
      method: 'DELETE',
    })
  }
}

/** 移动端交易流水服务实例。 */
export const defLedgerTransactionService = new LedgerTransactionServiceImpl()
