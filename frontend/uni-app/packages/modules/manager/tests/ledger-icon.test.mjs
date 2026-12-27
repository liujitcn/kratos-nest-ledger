import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { compileFunction } from 'node:vm'
import ts from 'typescript'

/** 使用模块实际的 RPC 枚举加载图标工具。 */
function loadModule(path, require) {
  const source = readFileSync(new URL(`../src/${path}.ts`, import.meta.url), 'utf8')
  const { outputText } = ts.transpileModule(source, {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  })
  const exports = {}
  compileFunction(outputText, ['exports', 'require'])(exports, require)
  return exports
}

const common = loadModule('rpc/manager/common/v1/common')
const ledger = loadModule('utils/ledger', () => common)

test('类目和支付渠道的所有候选都能渲染且包含渠道专用图标', () => {
  const keys = new Set(ledger.LEDGER_CATEGORY_ICON_OPTIONS.map(({ key }) => key))
  assert.equal(keys.size, ledger.LEDGER_CATEGORY_ICON_OPTIONS.length)
  for (const key of ['chat', 'cash', 'card', 'wallet']) assert.ok(keys.has(key))
  for (const key of keys) {
    assert.ok(ledger.LEDGER_ICON_PATHS[key])
    assert.equal(ledger.resolveLedgerIconKey(key), key)
    assert.equal(ledger.resolveLedgerImage({ icon: key }), '')
  }
  assert.equal(ledger.resolveLedgerIconKey('CreditCard'), 'card')
  assert.equal(ledger.resolveLedgerIconKey('ShoppingBag'), 'bag')
})

test('图片按类型展示，流水和统计兼容没有类型的上传路径', () => {
  const icon = '/data/ledger/images/icon.png'
  assert.equal(ledger.resolveLedgerImage({ icon, icon_type: 2 }), icon)
  assert.equal(ledger.resolveLedgerImage({ icon }), icon)
  assert.equal(ledger.resolveLedgerImage({ icon, icon_type: 1 }), '')
  assert.equal(ledger.resolveLedgerImage({ icon: 'wallet', icon_type: 2 }), '')
  assert.equal(ledger.resolveLedgerImage({ icon: 'blob:preview' }), '')
})

test('编辑兼容未标明类型的旧图片，选择状态不改变原始图标名', () => {
  const icon = '/data/image/images/old.png'
  assert.deepEqual(ledger.ledgerIconFormValue({ icon, icon_type: 0 }), { icon_type: 2, icon })
  assert.equal(ledger.ledgerIconFormValue({ name: '现金', icon: '' }, true).icon, 'cash')
  assert.equal(ledger.ledgerIconFormValue({ icon: 'el-icon-Wallet' }).icon, 'el-icon-Wallet')
  assert.equal(ledger.resolveLedgerIconKey('el-icon-Wallet'), 'wallet')
})

test('系统种子数据按固定编号回退图标，不依赖可被修改的名称', () => {
  assert.equal(
    ledger.resolveLedgerFallback({ id: 20001, name: 'Food & drinks', icon: '' }, false),
    'food',
  )
  assert.equal(ledger.resolveLedgerFallback({ id: 20013, name: '給与', icon: '' }, false), 'wallet')
  assert.equal(
    ledger.resolveLedgerFallback({ id: 21007, name: 'UnionPay QuickPass', icon: '' }, true),
    'card',
  )
  assert.equal(
    ledger.resolveLedgerFallback({ id: 30001, name: 'Pets', icon: '', direction: 2 }, false),
    'wallet',
  )
  assert.equal(ledger.LEDGER_SYSTEM_CATEGORY_HOUSING_ID, 20004)
  assert.equal(ledger.LEDGER_SYSTEM_CHANNEL_CASH_ID, 21003)
})

test('空图标、历史键和失效图片按名称或方向回退', () => {
  assert.equal(ledger.resolveLedgerFallback({ name: '餐饮', icon: '' }, false), 'food')
  assert.equal(ledger.resolveLedgerFallback({ name: '微信', icon: '/data/a.png' }, true), 'chat')
  assert.equal(ledger.resolveLedgerFallback({ icon: 'unknown', direction: 2 }, false), 'wallet')
  assert.equal(ledger.resolveLedgerFallback({ name: '现金', icon: 'CreditCard' }, true), 'card')
})
