import { http } from '@liujitcn/kratos-uni-app-core/utils/http'
import type {
  CreateLedgerCategoryMigrationRequest,
  CreateLedgerCategoryMigrationResponse,
  GetLedgerCategoryMigrationRequest,
  GetLedgerCategoryMigrationResponse,
  LedgerCategoryMigrationService,
} from '../../../../rpc/manager/app/v1/ledger_category_migration'

const URL = '/v1/app/ledger/category-migrations'

/** 移动端类目迁移服务。 */
export class LedgerCategoryMigrationServiceImpl implements LedgerCategoryMigrationService {
  /** 创建类目迁移批次。 */
  CreateMigration(
    request: CreateLedgerCategoryMigrationRequest,
  ): Promise<CreateLedgerCategoryMigrationResponse> {
    return http<CreateLedgerCategoryMigrationResponse>({
      url: URL,
      method: 'POST',
      data: request.migration,
    })
  }

  /** 查询类目迁移批次。 */
  GetMigration(
    request: GetLedgerCategoryMigrationRequest,
  ): Promise<GetLedgerCategoryMigrationResponse> {
    return http<GetLedgerCategoryMigrationResponse>({
      url: `${URL}/${request.migration_id}`,
      method: 'GET',
    })
  }
}

/** 移动端类目迁移服务实例。 */
export const defLedgerCategoryMigrationService = new LedgerCategoryMigrationServiceImpl()
