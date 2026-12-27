import service from "@liujitcn/kratos-admin-core/request";
import type { LedgerFamilyMemberService, PageLedgerFamilyMemberRequest, PageLedgerFamilyMemberResponse } from "../../../../rpc/manager/admin/v1/ledger_family_member";

const LEDGER_FAMILY_MEMBER_URL = "/v1/admin/ledger/family-members";

/** 管理端家庭成员查询服务适配器。 */
export class LedgerFamilyMemberServiceImpl implements LedgerFamilyMemberService {
  /** 分页查询家庭成员关系。 */
  PageLedgerFamilyMember(request: PageLedgerFamilyMemberRequest): Promise<PageLedgerFamilyMemberResponse> {
    return service<PageLedgerFamilyMemberRequest, PageLedgerFamilyMemberResponse>({ url: LEDGER_FAMILY_MEMBER_URL, method: "get", params: request });
  }
}

/** 管理端家庭成员查询服务默认实例。 */
export const defLedgerFamilyMemberService = new LedgerFamilyMemberServiceImpl();
