import service from "@liujitcn/kratos-admin-core/request";
import type { GetLedgerFamilyRequest, LedgerFamily, LedgerFamilyService, PageLedgerFamilyRequest, PageLedgerFamilyResponse } from "../../../../rpc/manager/admin/v1/ledger_family";

const LEDGER_FAMILY_URL = "/v1/admin/ledger/families";

/** 管理端家庭账本查询服务适配器。 */
export class LedgerFamilyServiceImpl implements LedgerFamilyService {
  /** 分页查询家庭账本。 */
  PageLedgerFamily(request: PageLedgerFamilyRequest): Promise<PageLedgerFamilyResponse> {
    return service<PageLedgerFamilyRequest, PageLedgerFamilyResponse>({ url: LEDGER_FAMILY_URL, method: "get", params: request });
  }

  /** 查询家庭账本详情。 */
  GetLedgerFamily(request: GetLedgerFamilyRequest): Promise<LedgerFamily> {
    return service<GetLedgerFamilyRequest, LedgerFamily>({ url: `${LEDGER_FAMILY_URL}/${request.id}`, method: "get" });
  }
}

/** 管理端家庭账本查询服务默认实例。 */
export const defLedgerFamilyService = new LedgerFamilyServiceImpl();
