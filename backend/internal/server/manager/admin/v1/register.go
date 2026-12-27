package v1

import (
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/liujitcn/kratos-kit/transport/mcp"
	adminv1 "github.com/liujitcn/kratos-nest-ledger/backend/api/gen/go/manager/admin/v1"
	servicev1 "github.com/liujitcn/kratos-nest-ledger/backend/internal/service/manager/admin/v1"
	"google.golang.org/grpc"
)

// Services 汇总当前业务管理端的服务实现。
type Services struct {
	LedgerCategory       *servicev1.LedgerCategoryService
	LedgerPaymentChannel *servicev1.LedgerPaymentChannelService
	LedgerTransaction    *servicev1.LedgerTransactionService
	LedgerFamily         *servicev1.LedgerFamilyService
	LedgerFamilyMember   *servicev1.LedgerFamilyMemberService
}

// RegisterGRPC 注册当前业务管理端的 gRPC 服务。
func (s Services) RegisterGRPC(srv grpc.ServiceRegistrar) {
	adminv1.RegisterRedactedLedgerCategoryServiceServer(srv, s.LedgerCategory)
	adminv1.RegisterRedactedLedgerPaymentChannelServiceServer(srv, s.LedgerPaymentChannel)
	adminv1.RegisterRedactedLedgerTransactionServiceServer(srv, s.LedgerTransaction)
	adminv1.RegisterRedactedLedgerFamilyServiceServer(srv, s.LedgerFamily)
	adminv1.RegisterRedactedLedgerFamilyMemberServiceServer(srv, s.LedgerFamilyMember)
}

// RegisterHTTP 注册当前业务管理端的 HTTP 服务。
func (s Services) RegisterHTTP(srv *http.Server) {
	adminv1.RegisterLedgerCategoryServiceHTTPServer(srv, adminv1.RedactedLedgerCategoryServiceServer(s.LedgerCategory))
	adminv1.RegisterLedgerPaymentChannelServiceHTTPServer(srv, adminv1.RedactedLedgerPaymentChannelServiceServer(s.LedgerPaymentChannel))
	adminv1.RegisterLedgerTransactionServiceHTTPServer(srv, adminv1.RedactedLedgerTransactionServiceServer(s.LedgerTransaction))
	adminv1.RegisterLedgerFamilyServiceHTTPServer(srv, adminv1.RedactedLedgerFamilyServiceServer(s.LedgerFamily))
	adminv1.RegisterLedgerFamilyMemberServiceHTTPServer(srv, adminv1.RedactedLedgerFamilyMemberServiceServer(s.LedgerFamilyMember))
}

// RegisterMCP 注册当前业务管理端的 MCP 工具。
func (s Services) RegisterMCP(mcpSrv *mcp.Server) {
	server := mcpSrv.MCPServer()
	adminv1.RegisterLedgerCategoryServiceMCPTools(server, s.LedgerCategory)
	adminv1.RegisterLedgerPaymentChannelServiceMCPTools(server, s.LedgerPaymentChannel)
	adminv1.RegisterLedgerTransactionServiceMCPTools(server, s.LedgerTransaction)
	adminv1.RegisterLedgerFamilyServiceMCPTools(server, s.LedgerFamily)
	adminv1.RegisterLedgerFamilyMemberServiceMCPTools(server, s.LedgerFamilyMember)
}
