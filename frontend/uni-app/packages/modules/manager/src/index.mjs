import { defineKratosAppModule } from '@liujitcn/kratos-uni-app-core/module'
import { LOCALE_MESSAGES } from './locales/generated.mjs'

/** manager 业务模块，注册本地页面与语言资源。 */
export default defineKratosAppModule({
  name: '@manager/uni-app-module',
  pages: {
    'pages/index/index': {
      style: {
        navigationStyle: 'custom',
        navigationBarTitleText: '',
      },
    },
    'pages/ledger/statistics/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/entry/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/family/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/fixed/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/mine/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/categories/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/category-migration/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
    'pages/ledger/channels/index': {
      style: { navigationStyle: 'custom', navigationBarTitleText: '' },
    },
  },
  icons: {
    LEDGER_HOME_DEFAULT: 'static/ledger-tabs/ledger_home_default.png',
    LEDGER_HOME_SELECTED: 'static/ledger-tabs/ledger_home_selected.png',
    LEDGER_CHART_DEFAULT: 'static/ledger-tabs/ledger_chart_default.png',
    LEDGER_CHART_SELECTED: 'static/ledger-tabs/ledger_chart_selected.png',
    LEDGER_PLUS_DEFAULT: 'static/ledger-tabs/ledger_plus_default.png',
    LEDGER_PLUS_SELECTED: 'static/ledger-tabs/ledger_plus_selected.png',
    LEDGER_USERS_DEFAULT: 'static/ledger-tabs/ledger_users_default.png',
    LEDGER_USERS_SELECTED: 'static/ledger-tabs/ledger_users_selected.png',
    LEDGER_USER_DEFAULT: 'static/ledger-tabs/ledger_user_default.png',
    LEDGER_USER_SELECTED: 'static/ledger-tabs/ledger_user_selected.png',
  },
  views: {
    LEDGER_HOME: 'pages/index/index',
    LEDGER_REPORT: 'pages/ledger/statistics/index',
    LEDGER_STATISTICS: 'pages/ledger/statistics/index',
    LEDGER_ENTRY: 'pages/ledger/entry/index',
    LEDGER_FAMILY: 'pages/ledger/family/index',
    LEDGER_FIXED: 'pages/ledger/fixed/index',
    LEDGER_MINE: 'pages/ledger/mine/index',
    LEDGER_CATEGORIES: 'pages/ledger/categories/index',
    LEDGER_CATEGORY_MIGRATION: 'pages/ledger/category-migration/index',
    LEDGER_CHANNELS: 'pages/ledger/channels/index',
  },
  messages: LOCALE_MESSAGES,
})
