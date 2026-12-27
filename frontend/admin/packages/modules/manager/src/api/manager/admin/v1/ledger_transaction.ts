import service from "@liujitcn/kratos-admin-core/request";
import type { GetLedgerTransactionRequest, LedgerTransaction, LedgerTransactionService, PageLedgerTransactionRequest, PageLedgerTransactionResponse } from "../../../../rpc/manager/admin/v1/ledger_transaction";

const LEDGER_TRANSACTION_URL = "/v1/admin/ledger/transactions";

/** 管理端交易流水查询服务适配器。 */
export class LedgerTransactionServiceImpl implements LedgerTransactionService {
  /** 分页查询交易流水。 */
  PageLedgerTransaction(request: PageLedgerTransactionRequest): Promise<PageLedgerTransactionResponse> {
    return service<PageLedgerTransactionRequest, PageLedgerTransactionResponse>({ url: LEDGER_TRANSACTION_URL, method: "get", params: request });
  }

  /** 查询交易流水详情。 */
  GetLedgerTransaction(request: GetLedgerTransactionRequest): Promise<LedgerTransaction> {
    return service<GetLedgerTransactionRequest, LedgerTransaction>({ url: `${LEDGER_TRANSACTION_URL}/${request.id}`, method: "get" });
  }
}

/** 管理端交易流水查询服务默认实例。 */
export const defLedgerTransactionService = new LedgerTransactionServiceImpl();
