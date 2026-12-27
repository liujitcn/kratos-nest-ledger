import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerCategoryRequest,
  CreateLedgerCategoryResponse,
  DeleteLedgerCategoryRequest,
  DeleteLedgerCategoryResponse,
  ListLedgerCategoriesRequest,
  ListLedgerCategoriesResponse,
  UpdateLedgerCategoryRequest,
  UpdateLedgerCategoryResponse,
  LedgerCategoryService,
} from '../../../../rpc/manager/app/v1/ledger_category'

const URL = '/v1/app/ledger/categories'

/** 移动端记账类目服务。 */
export class LedgerCategoryServiceImpl implements LedgerCategoryService {
  /** 查询可用类目。 */
  ListCategories(request: ListLedgerCategoriesRequest): Promise<ListLedgerCategoriesResponse> {
    return http<ListLedgerCategoriesResponse>({
      url: URL,
      method: 'GET',
      data: request,
    })
  }

  /** 创建自定义类目。 */
  CreateCategory(request: CreateLedgerCategoryRequest): Promise<CreateLedgerCategoryResponse> {
    return http<CreateLedgerCategoryResponse>({
      url: URL,
      method: 'POST',
      data: request.category,
    })
  }

  /** 更新自定义类目。 */
  UpdateCategory(request: UpdateLedgerCategoryRequest): Promise<UpdateLedgerCategoryResponse> {
    return http<UpdateLedgerCategoryResponse>({
      url: `${URL}/${request.category_id}`,
      method: 'PUT',
      data: request.category,
    })
  }

  /** 删除自定义类目。 */
  DeleteCategory(request: DeleteLedgerCategoryRequest): Promise<DeleteLedgerCategoryResponse> {
    return http<DeleteLedgerCategoryResponse>({
      url: `${URL}/${request.category_id}`,
      method: 'DELETE',
    })
  }
}

/** 移动端记账类目服务实例。 */
export const defLedgerCategoryService = new LedgerCategoryServiceImpl()
