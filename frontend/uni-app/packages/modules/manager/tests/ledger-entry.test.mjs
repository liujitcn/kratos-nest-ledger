import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import { compileFunction } from 'node:vm'
import { compileScript, parse } from '@vue/compiler-sfc'
import ts from 'typescript'

const requireHost = createRequire(new URL('../../../../apps/uni-app/package.json', import.meta.url))
const filename = 'LedgerEntrySheet.uvue'
const source = readFileSync(new URL('../src/components/' + filename, import.meta.url), 'utf8')
const { descriptor } = parse(source, { filename })
const { outputText } = ts.transpileModule(compileScript(descriptor, { id: 'entry' }).content, {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
})

/** 加载真实记账表单，模拟选图、文件服务和交易读写。 */
async function openEntry(transaction) {
  const requests = []
  const notices = []
  const uploads = []
  const date = '2026-12-01'
  const modules = {
    vue: { ...requireHost('vue'), onMounted() {}, onBeforeUnmount() {} },
    '@liujitcn/kratos-uni-app-core': { t: (key, params) => ({ key, ...params }) },
    '@liujitcn/kratos-uni-app-core/stores': { useUserStore: () => ({}) },
    '@liujitcn/kratos-uni-app-core/utils/file': { uploadFileList: () => uploads.shift() },
    '../utils/ledger-image': {
      chooseLedgerImages: () => ['local-a', 'local-b'],
      loadLedgerImage: async (path) => 'preview:' + path,
    },
    '../api/manager/app/v1/ledger_transaction': {
      defLedgerTransactionService: {
        GetTransaction: () => transaction,
        CreateTransaction: (request) => requests.push(request.transaction.attachment_paths),
        UpdateTransaction: (request) => requests.push(request.transaction.attachment_paths),
      },
    },
    '../rpc/manager/app/v1/ledger_transaction': {
      LedgerTransactionDirection: { LEDGER_TRANSACTION_DIRECTION_EXPENSE: 1 },
    },
    '../rpc/manager/common/v1/common': { Status: { STATUS_ACTIVE: 1 } },
    '../utils/ledger': { localDateKey: () => date, dateKey: () => date, parseYuanToFen: Number },
    '../utils/ledger-data': {
      listLedgerCategories: () => [{ id: 1, direction: 1, status: 1 }],
      listLedgerChannels: () => [],
    },
  }
  const exports = {}
  compileFunction(outputText, ['exports', 'require', 'uni'])(exports, (name) => modules[name], {
    showToast: ({ title }) => notices.push(title),
  })
  const entry = exports.default.setup({ transaction }, { expose() {}, emit() {} })
  await entry.loadEntry()
  return { entry, uploads, requests, notices }
}

test('记一笔可多选和追加，上传期间不能保存，再记一笔不沿用凭据', async () => {
  const { entry, uploads, requests } = await openEntry()
  entry.pressKey('1')
  uploads.push([{ url: 'a' }, { url: 'b' }], [{ url: 'c' }, { url: 'd' }])
  const pending = entry.chooseAttachments()
  await entry.saveEntry()
  assert.deepEqual(requests, [])
  await pending
  await entry.chooseAttachments()
  await entry.saveEntry(true)
  assert.deepEqual(requests, [['a', 'b', 'c', 'd']])
  assert.deepEqual(entry.attachments.value, [])
})

test('编辑时部分上传失败，保留旧凭据和成功项，提交原始路径', async () => {
  const { entry, uploads, requests, notices } = await openEntry({
    id: 42,
    direction: 1,
    category_id: 1,
    amount: 1200,
    attachment_paths: ['old-a', 'old-b'],
  })
  uploads.push([{ url: 'new-b' }])
  await entry.chooseAttachments()
  assert.deepEqual(notices, [{ key: 'module.ledger.entry.upload_failed', count: 1 }])
  assert.equal(entry.attachments.value[2].src, 'preview:new-b')
  await entry.saveEntry()
  assert.deepEqual(requests, [['old-a', 'old-b', 'new-b']])
})
