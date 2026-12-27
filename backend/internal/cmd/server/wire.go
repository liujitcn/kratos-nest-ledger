//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"github.com/liujitcn/kratos-kit/bootstrap"
	kratosnestledger "github.com/liujitcn/kratos-nest-ledger/backend"
)

// NewApp 通过项目根包的 ProviderSet 创建独立应用。
func NewApp(ctx *bootstrap.Context) (*kratos.App, func(), error) {
	panic(wire.Build(kratosnestledger.ProviderSet))
}
