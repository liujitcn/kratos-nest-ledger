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
  compilerOptions: {
    module: ts.ModuleKind.CommonJS,
    target: ts.ScriptTarget.ES2022,
  },
})

/** 加载真实记账表单，模拟选图、类目渠道、交易读写和删除确认。 */
async function openEntry(transaction, props = {}) {
  const requests = []
  const modals = []
  const events = []
  const notices = []
  const uploads = []
  const reads = []
  const date = '2026-12-01'
  const modules = {
    vue: { ...requireHost('vue'), onMounted() {}, onBeforeUnmount() {} },
    '@liujitcn/kratos-uni-app-core': {
      t: (key, params) => ({ key, ...params }),
    },
    '@liujitcn/kratos-uni-app-core/stores': { useUserStore: () => ({}) },
    '@liujitcn/kratos-uni-app-core/utils/file': {
      uploadFileList: () => uploads.shift(),
    },
    '../utils/ledger-image': {
      chooseLedgerImages: () => ['local-a', 'local-b'],
      loadLedgerImage: async (path) => 'preview:' + path,
    },
    '../api/manager/app/v1/ledger_transaction': {
      defLedgerTransactionService: {
        GetTransaction: () => transaction,
        CreateTransaction: (request) => requests.push(request.transaction.attachment_paths),
        UpdateTransaction: (request) => requests.push(request.transaction.attachment_paths),
        DeleteTransaction: (request) => requests.push(request),
      },
    },
    '../rpc/manager/app/v1/ledger_transaction': {
      LedgerTransactionDirection: { LEDGER_TRANSACTION_DIRECTION_EXPENSE: 1 },
    },
    '../rpc/manager/common/v1/common': { Status: { STATUS_ACTIVE: 1 } },
    '../utils/ledger': {
      localDateKey: () => date,
      dateKey: () => date,
      parseYuanToFen: Number,
    },
    '../utils/ledger-data': {
      listLedgerCategories: () => (reads.push('categories'), [{ id: 1, direction: 1, status: 1 }]),
      listLedgerChannels: () => (reads.push('channels'), []),
    },
    '../utils/ledger-guest': {
      createGuestCategories: () => [{ id: 20001, direction: 1, status: 1 }],
    },
  }
  const exports = {}
  compileFunction(outputText, ['exports', 'require', 'uni'])(exports, (name) => modules[name], {
    showToast: ({ title }) => notices.push(title),
    showModal: (options) => modals.push(options),
  })
  const entry = exports.default.setup(
    { transaction, ...props },
    {
      expose() {},
      emit: (name, payload) => events.push(payload ? [name, payload] : name),
    },
  )
  await entry.loadEntry()
  return { entry, uploads, requests, notices, modals, events, reads }
}

test('游客试填不读私有选项、不上传或写入，保存时只传递草稿', async () => {
  const { entry, requests, uploads, events, reads } = await openEntry(undefined, { guest: true })
  assert.deepEqual(reads, [])
  assert.equal(entry.entryAmount.value, '')
  await entry.saveEntry()
  assert.deepEqual(events, [])
  await entry.chooseAttachments()
  assert.deepEqual(entry.attachments.value, [])
  assert.deepEqual(uploads, [])
  entry.pressKey('8')
  await entry.saveEntry()
  assert.deepEqual(requests, [])
  assert.deepEqual(events, [
    ['requestLogin', { amount: 8, direction: 1, categoryId: 20001, date: '2026-12-01' }],
  ])
})

test('登录后恢复试填金额和日期，已停用的内置类目需要重新选择', async () => {
  const draft = {
    amount: 850,
    direction: 1,
    categoryId: 20001,
    date: '2026-11-30',
  }
  const { entry, requests, reads } = await openEntry(undefined, { draft })
  assert.deepEqual(reads, ['categories', 'channels'])
  assert.equal(entry.entryAmount.value, '8.50')
  assert.equal(entry.entryDate.value, '2026-11-30')
  assert.equal(entry.entryCategoryId.value, 0)
  assert.deepEqual(requests, [])
})

test('H5 账本页将底栏和编辑层限制在系统确认框之下', () => {
  const frame = readFileSync(
    new URL('../src/components/LedgerPageFrame.uvue', import.meta.url),
    'utf8',
  )
  const page = parse(frame).descriptor.styles[0].content.match(/\.ledger-page\s*\{([^}]*)\}/)[1]
  assert.match(page, /position:\s*relative;/)
  assert.match(page, /#ifdef H5[^#]*z-index:\s*0;[^#]*#endif/)
})

test('删除账目取消后保留输入，再次确认才删除并刷新', async () => {
  const { entry, requests, modals, events } = await openEntry({
    id: 42,
    direction: 1,
    category_id: 1,
    amount: 1200,
  })
  entry.entryAmount.value = '35.60'
  entry.onEntryDateChange('2026-11-30')
  entry.deleteEntry()
  assert.deepEqual(requests, [])
  await modals.shift().success({ confirm: false, cancel: true })
  assert.deepEqual(requests, [])
  assert.deepEqual(events, [])
  assert.equal(entry.entryAmount.value, '35.60')
  assert.equal(entry.entryDate.value, '2026-11-30')

  entry.deleteEntry()
  await modals.shift().success({ confirm: true, cancel: false })
  assert.deepEqual(requests, [{ transaction_id: 42 }])
  assert.deepEqual(events, ['saved'])
})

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
