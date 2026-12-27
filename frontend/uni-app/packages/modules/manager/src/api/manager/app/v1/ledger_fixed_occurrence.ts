import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  ConfirmLedgerFixedOccurrenceRequest,
  ConfirmLedgerFixedOccurrenceResponse,
  ListLedgerFixedOccurrencesRequest,
  ListLedgerFixedOccurrencesResponse,
  SkipLedgerFixedOccurrenceRequest,
  SkipLedgerFixedOccurrenceResponse,
  LedgerFixedOccurrenceService,
} from '../../../../rpc/manager/app/v1/ledger_fixed_occurrence'

const URL = '/v1/app/ledger/fixed-occurrences'

/** 移动端固定支出发生记录服务。 */
export class LedgerFixedOccurrenceServiceImpl implements LedgerFixedOccurrenceService {
  /** 查询发生记录。 */
  ListOccurrences(
    request: ListLedgerFixedOccurrencesRequest,
  ): Promise<ListLedgerFixedOccurrencesResponse> {
    return http<ListLedgerFixedOccurrencesResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 确认发生记录。 */
  ConfirmOccurrence(
    request: ConfirmLedgerFixedOccurrenceRequest,
  ): Promise<ConfirmLedgerFixedOccurrenceResponse> {
    return http<ConfirmLedgerFixedOccurrenceResponse>({
      url: `${URL}/${request.occurrence_id}/confirm`,
      method: 'POST',
      data: request,
    })
  }

  /** 跳过发生记录。 */
  SkipOccurrence(
    request: SkipLedgerFixedOccurrenceRequest,
  ): Promise<SkipLedgerFixedOccurrenceResponse> {
    return http<SkipLedgerFixedOccurrenceResponse>({
      url: `${URL}/${request.occurrence_id}/skip`,
      method: 'POST',
      data: request,
    })
  }
}

/** 移动端固定支出发生记录服务实例。 */
export const defLedgerFixedOccurrenceService = new LedgerFixedOccurrenceServiceImpl()
