package v1

import (
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/liujitcn/kratos-kit/transport/mcp"
	appv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/app/v1"
	v1 "github.com/liujitcn/kratos-nest-ledger/backend/internal/service/manager/app/v1"
	"google.golang.org/grpc"
)

// Services 汇总当前业务应用端的服务实现。
type Services struct {
	LedgerCategory           *v1.LedgerCategoryService
	LedgerPaymentChannel     *v1.LedgerPaymentChannelService
	LedgerTransaction        *v1.LedgerTransactionService
	LedgerTransactionHistory *v1.LedgerTransactionHistoryService
	LedgerOverview           *v1.LedgerOverviewService
	LedgerStatistics         *v1.LedgerStatisticsService
	LedgerBudget             *v1.LedgerBudgetService
	LedgerFamily             *v1.LedgerFamilyService
	LedgerFamilyMember       *v1.LedgerFamilyMemberService
	LedgerCategoryMigration  *v1.LedgerCategoryMigrationService
	LedgerFixedRule          *v1.LedgerFixedRuleService
	LedgerFixedOccurrence    *v1.LedgerFixedOccurrenceService
}

// RegisterGRPC 注册当前业务应用端的 gRPC 服务。
func (s Services) RegisterGRPC(srv grpc.ServiceRegistrar) {
	appv1.RegisterLedgerCategoryServiceServer(srv, s.LedgerCategory)
	appv1.RegisterLedgerPaymentChannelServiceServer(srv, s.LedgerPaymentChannel)
	appv1.RegisterLedgerTransactionServiceServer(srv, s.LedgerTransaction)
	appv1.RegisterLedgerTransactionHistoryServiceServer(srv, s.LedgerTransactionHistory)
	appv1.RegisterLedgerOverviewServiceServer(srv, s.LedgerOverview)
	appv1.RegisterLedgerStatisticsServiceServer(srv, s.LedgerStatistics)
	appv1.RegisterLedgerBudgetServiceServer(srv, s.LedgerBudget)
	appv1.RegisterLedgerFamilyServiceServer(srv, s.LedgerFamily)
	appv1.RegisterLedgerFamilyMemberServiceServer(srv, s.LedgerFamilyMember)
	appv1.RegisterLedgerCategoryMigrationServiceServer(srv, s.LedgerCategoryMigration)
	appv1.RegisterLedgerFixedRuleServiceServer(srv, s.LedgerFixedRule)
	appv1.RegisterLedgerFixedOccurrenceServiceServer(srv, s.LedgerFixedOccurrence)
}

// RegisterHTTP 注册当前业务应用端的 HTTP 服务。
func (s Services) RegisterHTTP(srv *http.Server) {
	appv1.RegisterLedgerCategoryServiceHTTPServer(srv, appv1.RedactedLedgerCategoryServiceServer(s.LedgerCategory))
	appv1.RegisterLedgerPaymentChannelServiceHTTPServer(srv, appv1.RedactedLedgerPaymentChannelServiceServer(s.LedgerPaymentChannel))
	appv1.RegisterLedgerTransactionServiceHTTPServer(srv, appv1.RedactedLedgerTransactionServiceServer(s.LedgerTransaction))
	appv1.RegisterLedgerTransactionHistoryServiceHTTPServer(srv, appv1.RedactedLedgerTransactionHistoryServiceServer(s.LedgerTransactionHistory))
	appv1.RegisterLedgerOverviewServiceHTTPServer(srv, appv1.RedactedLedgerOverviewServiceServer(s.LedgerOverview))
	appv1.RegisterLedgerStatisticsServiceHTTPServer(srv, appv1.RedactedLedgerStatisticsServiceServer(s.LedgerStatistics))
	appv1.RegisterLedgerBudgetServiceHTTPServer(srv, appv1.RedactedLedgerBudgetServiceServer(s.LedgerBudget))
	appv1.RegisterLedgerFamilyServiceHTTPServer(srv, appv1.RedactedLedgerFamilyServiceServer(s.LedgerFamily))
	appv1.RegisterLedgerFamilyMemberServiceHTTPServer(srv, appv1.RedactedLedgerFamilyMemberServiceServer(s.LedgerFamilyMember))
	appv1.RegisterLedgerCategoryMigrationServiceHTTPServer(srv, appv1.RedactedLedgerCategoryMigrationServiceServer(s.LedgerCategoryMigration))
	appv1.RegisterLedgerFixedRuleServiceHTTPServer(srv, appv1.RedactedLedgerFixedRuleServiceServer(s.LedgerFixedRule))
	appv1.RegisterLedgerFixedOccurrenceServiceHTTPServer(srv, appv1.RedactedLedgerFixedOccurrenceServiceServer(s.LedgerFixedOccurrence))
}

// RegisterMCP 注册当前业务应用端的 MCP 工具。
func (s Services) RegisterMCP(mcpSrv *mcp.Server) {}
