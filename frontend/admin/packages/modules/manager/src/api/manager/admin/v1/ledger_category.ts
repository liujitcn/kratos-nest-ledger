import service from "@liujitcn/kratos-admin-core/request";
import type {
  CreateLedgerCategoryRequest,
  DeleteLedgerCategoryRequest,
  GetLedgerCategoryRequest,
  LedgerCategory,
  LedgerCategoryService,
  PageLedgerCategoryRequest,
  PageLedgerCategoryResponse,
  SetLedgerCategoryStatusRequest,
  UpdateLedgerCategoryRequest
} from "../../../../rpc/manager/admin/v1/ledger_category";
import type { Empty } from "../../../../rpc/google/protobuf/empty";

const LEDGER_CATEGORY_URL = "/v1/admin/ledger/category";

/** 系统记账类目管理服务适配器。 */
export class LedgerCategoryServiceImpl implements LedgerCategoryService {
  /** 分页查询系统记账类目。 */
  PageLedgerCategory(request: PageLedgerCategoryRequest): Promise<PageLedgerCategoryResponse> {
    return service<PageLedgerCategoryRequest, PageLedgerCategoryResponse>({
      url: LEDGER_CATEGORY_URL,
      method: "get",
      params: request
    });
  }

  /** 查询系统记账类目详情。 */
  GetLedgerCategory(request: GetLedgerCategoryRequest): Promise<LedgerCategory> {
    return service<GetLedgerCategoryRequest, LedgerCategory>({
      url: `${LEDGER_CATEGORY_URL}/${request.id}`,
      method: "get"
    });
  }

  /** 创建系统记账类目。 */
  CreateLedgerCategory(request: CreateLedgerCategoryRequest): Promise<LedgerCategory> {
    return service<LedgerCategory | undefined, LedgerCategory>({
      url: LEDGER_CATEGORY_URL,
      method: "post",
      data: request.category
    });
  }

  /** 更新系统记账类目。 */
  UpdateLedgerCategory(request: UpdateLedgerCategoryRequest): Promise<LedgerCategory> {
    return service<LedgerCategory | undefined, LedgerCategory>({
      url: `${LEDGER_CATEGORY_URL}/${request.category?.id ?? ""}`,
      method: "put",
      data: request.category
    });
  }

  /** 删除系统记账类目。 */
  DeleteLedgerCategory(request: DeleteLedgerCategoryRequest): Promise<Empty> {
    return service<DeleteLedgerCategoryRequest, Empty>({
      url: `${LEDGER_CATEGORY_URL}/${request.id}`,
      method: "delete"
    });
  }

  /** 设置系统记账类目状态。 */
  SetLedgerCategoryStatus(request: SetLedgerCategoryStatusRequest): Promise<LedgerCategory> {
    return service<SetLedgerCategoryStatusRequest, LedgerCategory>({
      url: `${LEDGER_CATEGORY_URL}/${request.id}/status`,
      method: "put",
      data: request
    });
  }
}

/** 系统记账类目管理服务默认实例。 */
export const defLedgerCategoryService = new LedgerCategoryServiceImpl();
