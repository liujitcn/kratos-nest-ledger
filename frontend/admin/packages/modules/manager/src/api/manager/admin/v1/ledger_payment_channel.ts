import service from "@liujitcn/kratos-admin-core/request";
import type {
  CreateLedgerPaymentChannelRequest,
  DeleteLedgerPaymentChannelRequest,
  GetLedgerPaymentChannelRequest,
  LedgerPaymentChannel,
  LedgerPaymentChannelService,
  PageLedgerPaymentChannelRequest,
  PageLedgerPaymentChannelResponse,
  SetLedgerPaymentChannelStatusRequest,
  UpdateLedgerPaymentChannelRequest
} from "../../../../rpc/manager/admin/v1/ledger_payment_channel";
import type { Empty } from "../../../../rpc/google/protobuf/empty";

const LEDGER_PAYMENT_CHANNEL_URL = "/v1/admin/ledger/payment-channel";

/** 系统支付渠道管理服务适配器。 */
export class LedgerPaymentChannelServiceImpl implements LedgerPaymentChannelService {
  /** 分页查询系统支付渠道。 */
  PageLedgerPaymentChannel(request: PageLedgerPaymentChannelRequest): Promise<PageLedgerPaymentChannelResponse> {
    return service<PageLedgerPaymentChannelRequest, PageLedgerPaymentChannelResponse>({
      url: LEDGER_PAYMENT_CHANNEL_URL,
      method: "get",
      params: request
    });
  }

  /** 查询系统支付渠道详情。 */
  GetLedgerPaymentChannel(request: GetLedgerPaymentChannelRequest): Promise<LedgerPaymentChannel> {
    return service<GetLedgerPaymentChannelRequest, LedgerPaymentChannel>({
      url: `${LEDGER_PAYMENT_CHANNEL_URL}/${request.id}`,
      method: "get"
    });
  }

  /** 创建系统支付渠道。 */
  CreateLedgerPaymentChannel(request: CreateLedgerPaymentChannelRequest): Promise<LedgerPaymentChannel> {
    return service<LedgerPaymentChannel | undefined, LedgerPaymentChannel>({
      url: LEDGER_PAYMENT_CHANNEL_URL,
      method: "post",
      data: request.payment_channel
    });
  }

  /** 更新系统支付渠道。 */
  UpdateLedgerPaymentChannel(request: UpdateLedgerPaymentChannelRequest): Promise<LedgerPaymentChannel> {
    return service<LedgerPaymentChannel | undefined, LedgerPaymentChannel>({
      url: `${LEDGER_PAYMENT_CHANNEL_URL}/${request.payment_channel?.id ?? ""}`,
      method: "put",
      data: request.payment_channel
    });
  }

  /** 删除系统支付渠道。 */
  DeleteLedgerPaymentChannel(request: DeleteLedgerPaymentChannelRequest): Promise<Empty> {
    return service<DeleteLedgerPaymentChannelRequest, Empty>({
      url: `${LEDGER_PAYMENT_CHANNEL_URL}/${request.id}`,
      method: "delete"
    });
  }

  /** 设置系统支付渠道状态。 */
  SetLedgerPaymentChannelStatus(request: SetLedgerPaymentChannelStatusRequest): Promise<LedgerPaymentChannel> {
    return service<SetLedgerPaymentChannelStatusRequest, LedgerPaymentChannel>({
      url: `${LEDGER_PAYMENT_CHANNEL_URL}/${request.id}/status`,
      method: "put",
      data: request
    });
  }
}

/** 系统支付渠道管理服务默认实例。 */
export const defLedgerPaymentChannelService = new LedgerPaymentChannelServiceImpl();
