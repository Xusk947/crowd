package main

//go:generate swag init

import (
	"fiber-di-server-template/internal/pkg"
	"fiber-di-server-template/internal/server"
	"go.uber.org/fx"

	_ "fiber-di-server-template/docs"
)

// @title           My Project API
// @version         1.0
// @description     This is the API documentation for my project.
// @BasePath        /
// @SecurityDefinitions.apiKey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	fx.New(fx.Options(pkg.Module, server.Module)).Run()
}
