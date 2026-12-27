package v1

import (
	"github.com/google/wire"
)

// ProviderSet 提供当前业务的 app 端依赖。
var ProviderSet = wire.NewSet(
	NewLedgerCategoryService,
	NewLedgerPaymentChannelService,
	NewLedgerTransactionService,
	NewLedgerTransactionHistoryService,
	NewLedgerOverviewService,
	NewLedgerStatisticsService,
	NewLedgerBudgetService,
	NewLedgerFamilyService,
	NewLedgerFamilyMemberService,
	NewLedgerCategoryMigrationService,
	NewLedgerFixedRuleService,
	NewLedgerFixedOccurrenceService,
)
