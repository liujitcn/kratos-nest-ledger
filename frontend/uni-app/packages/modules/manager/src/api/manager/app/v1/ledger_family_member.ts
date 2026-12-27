import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  ApplyFamilyRequest,
  ApplyFamilyResponse,
  LeaveLedgerFamilyRequest,
  LeaveLedgerFamilyResponse,
  LedgerFamilyMemberService,
  ListLedgerFamilyMembersRequest,
  ListLedgerFamilyMembersResponse,
  RemoveMemberRequest,
  RemoveMemberResponse,
  ReviewApplicationRequest,
  ReviewApplicationResponse,
  WithdrawApplicationRequest,
  WithdrawApplicationResponse,
} from '../../../../rpc/manager/app/v1/ledger_family_member'

const URL = '/v1/app/ledger/family'

/** 移动端家庭成员服务。 */
export class LedgerFamilyMemberServiceImpl implements LedgerFamilyMemberService {
  /** 查询家庭成员和待审申请。 */
  ListMembers(request: ListLedgerFamilyMembersRequest): Promise<ListLedgerFamilyMembersResponse> {
    return http<ListLedgerFamilyMembersResponse>({
      url: `${URL}/members`,
      method: 'GET',
      data: request,
    })
  }

  /** 确认预览后提交加入申请。 */
  ApplyFamily(request: ApplyFamilyRequest): Promise<ApplyFamilyResponse> {
    return http<ApplyFamilyResponse>({
      url: `${URL}/apply`,
      method: 'POST',
      data: request,
    })
  }

  /** 同意或拒绝指定版本的申请。 */
  ReviewApplication(request: ReviewApplicationRequest): Promise<ReviewApplicationResponse> {
    return http<ReviewApplicationResponse>({
      url: `${URL}/review`,
      method: 'POST',
      data: request,
    })
  }

  /** 撤回当前用户的待审申请。 */
  WithdrawApplication(request: WithdrawApplicationRequest): Promise<WithdrawApplicationResponse> {
    return http<WithdrawApplicationResponse>({
      url: `${URL}/withdraw`,
      method: 'POST',
      data: request,
    })
  }

  /** 创建者移除普通成员。 */
  RemoveMember(request: RemoveMemberRequest): Promise<RemoveMemberResponse> {
    return http<RemoveMemberResponse>({
      url: `${URL}/remove`,
      method: 'POST',
      data: request,
    })
  }

  /** 当前用户退出家庭。 */
  LeaveFamily(request: LeaveLedgerFamilyRequest): Promise<LeaveLedgerFamilyResponse> {
    return http<LeaveLedgerFamilyResponse>({
      url: `${URL}/members/me`,
      method: 'DELETE',
      data: request,
    })
  }
}

/** 移动端家庭成员服务实例。 */
export const defLedgerFamilyMemberService = new LedgerFamilyMemberServiceImpl()
