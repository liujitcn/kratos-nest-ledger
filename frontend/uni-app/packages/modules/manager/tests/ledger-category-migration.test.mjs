import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import test from 'node:test'
import { parse } from '@vue/compiler-sfc'

const requireHost = createRequire(new URL('../../../../apps/uni-app/package.json', import.meta.url))
const { createSSRApp } = requireHost('vue')
const { renderToString } = requireHost('vue/server-renderer')
const filename = '../src/views/pages/ledger/category-migration/index.uvue'
const { descriptor } = parse(readFileSync(new URL(filename, import.meta.url), 'utf8'), { filename })

for (const [completed, detail, count, total, failed] of [
  [{}, {}, 0, 0, 0],
  [{ success_count: 3 }, { total_count: 3 }, 3, 3, 0],
  [{ success_count: 2 }, { total_count: 5, failed_count: 3 }, 2, 5, 3],
]) {
  test(`类目迁移结果按实际计数展示，缺失补零：${count}/${total}/${failed}`, async () => {
    const messages = {}
    const app = createSSRApp({
      template: descriptor.template.content,
      components: { LedgerPageFrame: (_, { slots }) => slots.default() },
      setup: () => ({
        completed,
        detail,
        loading: false,
        errorMessage: '',
        goBack() {},
        t(key, params) {
          messages[key] = params
          return key
        },
      }),
    })
    app.config.compilerOptions.isCustomElement = (tag) => tag !== 'LedgerPageFrame'
    await renderToString(app)
    assert.deepEqual(messages['module.ledger.migration.saved'], { count })
    assert.deepEqual(messages['module.ledger.migration.summary'], {
      total,
      failed,
    })
  })
}
