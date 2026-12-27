import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerFamilyRequest,
  CreateLedgerFamilyResponse,
  DissolveLedgerFamilyRequest,
  DissolveLedgerFamilyResponse,
  GetInviteQrRequest,
  GetInviteQrResponse,
  GetLedgerFamilyRequest,
  GetLedgerFamilyResponse,
  LedgerFamilyService,
  PreviewFamilyRequest,
  PreviewFamilyResponse,
  RenameLedgerFamilyRequest,
  RenameLedgerFamilyResponse,
} from '../../../../rpc/manager/app/v1/ledger_family'

const URL = '/v1/app/ledger/family'

/** 移动端家庭基础信息服务。 */
export class LedgerFamilyServiceImpl implements LedgerFamilyService {
  /** 查询当前家庭和待审申请。 */
  GetFamily(request: GetLedgerFamilyRequest): Promise<GetLedgerFamilyResponse> {
    return http<GetLedgerFamilyResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 创建家庭。 */
  CreateFamily(request: CreateLedgerFamilyRequest): Promise<CreateLedgerFamilyResponse> {
    return http<CreateLedgerFamilyResponse>({
      url: URL,
      method: 'POST',
      data: request.family,
    })
  }

  /** 修改当前家庭的名称。 */
  RenameFamily(request: RenameLedgerFamilyRequest): Promise<RenameLedgerFamilyResponse> {
    return http<RenameLedgerFamilyResponse>({
      url: `${URL}/${request.family_id}`,
      method: 'PUT',
      data: request.family,
    })
  }

  /** 解散创建者确认的家庭。 */
  DissolveFamily(request: DissolveLedgerFamilyRequest): Promise<DissolveLedgerFamilyResponse> {
    return http<DissolveLedgerFamilyResponse>({
      url: `${URL}/${request.family_id}`,
      method: 'DELETE',
    })
  }

  /** 获取或刷新创建者的邀请二维码。 */
  GetInviteQr(request: GetInviteQrRequest): Promise<GetInviteQrResponse> {
    return http<GetInviteQrResponse>({
      url: `${URL}/qr`,
      method: 'POST',
      data: request,
    })
  }

  /** 扫码后预览家庭和创建者信息。 */
  PreviewFamily(request: PreviewFamilyRequest): Promise<PreviewFamilyResponse> {
    return http<PreviewFamilyResponse>({
      url: `${URL}/preview`,
      method: 'POST',
      data: request,
    })
  }
}

/** 移动端家庭基础信息服务实例。 */
export const defLedgerFamilyService = new LedgerFamilyServiceImpl()
