import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerPaymentChannelRequest,
  CreateLedgerPaymentChannelResponse,
  DeleteLedgerPaymentChannelRequest,
  DeleteLedgerPaymentChannelResponse,
  ListLedgerPaymentChannelsRequest,
  ListLedgerPaymentChannelsResponse,
  UpdateLedgerPaymentChannelRequest,
  UpdateLedgerPaymentChannelResponse,
  LedgerPaymentChannelService,
} from '../../../../rpc/manager/app/v1/ledger_payment_channel'

const URL = '/v1/app/ledger/payment-channels'

/** 移动端支付渠道服务。 */
export class LedgerPaymentChannelServiceImpl implements LedgerPaymentChannelService {
  /** 查询可用支付渠道。 */
  ListPaymentChannels(
    request: ListLedgerPaymentChannelsRequest,
  ): Promise<ListLedgerPaymentChannelsResponse> {
    return http<ListLedgerPaymentChannelsResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 创建自定义支付渠道。 */
  CreatePaymentChannel(
    request: CreateLedgerPaymentChannelRequest,
  ): Promise<CreateLedgerPaymentChannelResponse> {
    return http<CreateLedgerPaymentChannelResponse>({
      url: URL,
      method: 'POST',
      data: request.payment_channel,
    })
  }

  /** 更新自定义支付渠道。 */
  UpdatePaymentChannel(
    request: UpdateLedgerPaymentChannelRequest,
  ): Promise<UpdateLedgerPaymentChannelResponse> {
    return http<UpdateLedgerPaymentChannelResponse>({
      url: `${URL}/${request.payment_channel_id}`,
      method: 'PUT',
      data: request.payment_channel,
    })
  }

  /** 删除自定义支付渠道。 */
  DeletePaymentChannel(
    request: DeleteLedgerPaymentChannelRequest,
  ): Promise<DeleteLedgerPaymentChannelResponse> {
    return http<DeleteLedgerPaymentChannelResponse>({
      url: `${URL}/${request.payment_channel_id}`,
      method: 'DELETE',
    })
  }
}

/** 移动端支付渠道服务实例。 */
export const defLedgerPaymentChannelService = new LedgerPaymentChannelServiceImpl()
