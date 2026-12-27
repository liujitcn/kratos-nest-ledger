import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { compileFunction } from 'node:vm'
import ts from 'typescript'

/** 加载真实请求封装，在 uni-app 请求层接收参数的位置捕获请求。 */
function loadService(file, name) {
  const source = readFileSync(
    new URL(`../src/api/manager/app/v1/ledger_${file}.ts`, import.meta.url),
    'utf8',
  )
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  })
  const exports = {}
  compileFunction(outputText, ['exports', 'require'])(exports, (specifier) => {
    assert.equal(specifier, '@liujitcn/kratos-uni-app-core/utils/http')
    return { http: async (options) => options }
  })
  return exports[`defLedger${name}Service`]
}

const family = loadService('family', 'Family')
const member = loadService('family_member', 'FamilyMember')
const token = `ledger-family:42:${'a'.repeat(41)}-_`
const application = { member_id: 17, application_version: 3 }

for (const [service, operation, method, path, body] of [
  [family, 'GetFamily', 'GET', '', {}],
  [family, 'GetInviteQr', 'POST', '/qr', { refresh: false }],
  [family, 'GetInviteQr', 'POST', '/qr', { refresh: true }],
  [family, 'PreviewFamily', 'POST', '/preview', { token }],
  [member, 'ListMembers', 'GET', '/members', {}],
  [member, 'ApplyFamily', 'POST', '/apply', { token }],
  [member, 'ReviewApplication', 'POST', '/review', { ...application, approve: true }],
  [member, 'ReviewApplication', 'POST', '/review', { ...application, approve: false }],
  [member, 'WithdrawApplication', 'POST', '/withdraw', application],
  [member, 'RemoveMember', 'POST', '/remove', { member_id: 17 }],
  [member, 'LeaveFamily', 'DELETE', '/members/me', {}],
]) {
  test(`${operation} 直接传递家庭请求 ${JSON.stringify(body)}`, async () => {
    const actual = await service[operation]({ ...body })
    assert.equal(actual.method, method)
    assert.equal(actual.url, `/v1/app/ledger/family${path}`)
    assert.deepEqual(actual.data, body)
  })
}

const contracts = [
  [
    'budget',
    'Budget',
    'budget',
    { scope: 1, month: '2026-12', amount: 50000 },
    [['UpsertBudget', 'PUT', 'budget']],
  ],
  [
    'category',
    'Category',
    'category',
    { direction: 1, name: '工作餐', icon: 'work' },
    [
      ['CreateCategory', 'POST', 'categories'],
      ['UpdateCategory', 'PUT', 'categories/42', { category_id: 42 }],
    ],
  ],
  [
    'category_migration',
    'CategoryMigration',
    'migration',
    {
      source_category_id: 42,
      target_category_id: 43,
      mode: 1,
    },
    [['CreateMigration', 'POST', 'category-migrations']],
  ],
  [
    'family',
    'Family',
    'family',
    { name: '家庭账本' },
    [
      ['CreateFamily', 'POST', 'family'],
      ['RenameFamily', 'PUT', 'family/42', { family_id: 42 }],
    ],
  ],
  [
    'fixed_rule',
    'FixedRule',
    'rule',
    { name: '每月房租', amount: 100000 },
    [
      ['CreateRule', 'POST', 'fixed-rules'],
      ['UpdateRule', 'PUT', 'fixed-rules/42', { rule_id: 42 }],
    ],
  ],
  [
    'payment_channel',
    'PaymentChannel',
    'payment_channel',
    {
      name: '公司饭卡',
      icon_type: 1,
      icon: 'work',
      sort_order: 0,
    },
    [
      ['CreatePaymentChannel', 'POST', 'payment-channels'],
      ['UpdatePaymentChannel', 'PUT', 'payment-channels/42', { payment_channel_id: 42 }],
    ],
  ],
  [
    'transaction',
    'Transaction',
    'transaction',
    {
      amount: 1200,
      category_id: 42,
      attachment_paths: ['/data/ledger/a.jpg', '/data/ledger/b.png'],
    },
    [
      ['CreateTransaction', 'POST', 'transactions'],
      [
        'UpdateTransaction',
        'PUT',
        'transactions/42',
        { transaction_id: 42 },
        {
          change_reason: '补录午餐 & 凭据',
        },
      ],
    ],
  ],
]

for (const [file, name, bodyField, body, operations] of contracts) {
  for (const [operation, method, path, pathParams, query = {}] of operations) {
    if (file === 'category' || file === 'payment_channel') {
      test(`${operation} 传递图片类型和原始文件路径`, async () => {
        const service = loadService(file, name)
        const data = { ...body, icon_type: 2, icon: '/data/ledger/images/2026/12/25/icon.png' }
        const actual = await service[operation]({ ...pathParams, [bodyField]: data })
        assert.deepEqual(actual.data, data)
      })
    }
    test(`${operation} 按 Proto 绑定发送 URL 和请求体`, async () => {
      const service = loadService(file, name)
      const actual = await service[operation]({ ...pathParams, ...query, [bodyField]: body })
      const url = new URL(actual.url, 'http://localhost')
      assert.equal(actual.method, method)
      assert.equal(url.pathname, `/v1/app/ledger/${path}`)
      assert.deepEqual(actual.data, body)
      assert.deepEqual(Object.fromEntries(url.searchParams), query)
    })
  }
}

const page = { page_token: '10', page_size: 10 }
const occurrence = { occurrence_id: 42, request_id: 'confirm-42' }
const skip = { occurrence_id: 42, request_id: 'skip-42' }
for (const [file, name, operation, method, path, request, data] of [
  ['family', 'Family', 'DissolveFamily', 'DELETE', 'family/42', { family_id: 42 }],
  ['category', 'Category', 'DeleteCategory', 'DELETE', 'categories/42', { category_id: 42 }],
  [
    'payment_channel',
    'PaymentChannel',
    'DeletePaymentChannel',
    'DELETE',
    'payment-channels/42',
    { payment_channel_id: 42 },
  ],
  ['fixed_rule', 'FixedRule', 'DeleteRule', 'DELETE', 'fixed-rules/42', { rule_id: 42 }],
  [
    'category_migration',
    'CategoryMigration',
    'GetMigration',
    'GET',
    'category-migrations/42',
    { migration_id: 42 },
  ],
  [
    'transaction_history',
    'TransactionHistory',
    'ListHistories',
    'GET',
    'transactions/42/histories',
    { transaction_id: 42, ...page },
    page,
  ],
  ['fixed_rule', 'FixedRule', 'GetRule', 'GET', 'fixed-rules/42', { rule_id: 42 }],
  [
    'fixed_occurrence',
    'FixedOccurrence',
    'ConfirmOccurrence',
    'POST',
    'fixed-occurrences/42/confirm',
    occurrence,
    occurrence,
  ],
  [
    'fixed_occurrence',
    'FixedOccurrence',
    'SkipOccurrence',
    'POST',
    'fixed-occurrences/42/skip',
    skip,
    skip,
  ],
]) {
  test(operation + ' 区分路径参数、分页查询和操作请求体', async () => {
    const actual = await loadService(file, name)[operation](request)
    assert.equal(actual.method, method)
    assert.equal(actual.url, '/v1/app/ledger/' + path)
    assert.deepEqual(actual.data, data)
  })
}
