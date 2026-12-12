package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/http/route"
	"github.com/Hidayathamir/karcisdotcom/internal/provider"
	"github.com/Hidayathamir/karcisdotcom/pkg/errkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/otelkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

//	@title	Karcisdotcom

//	@securityDefinitions.apikey	SimpleApiKeyAuth
//	@in							header
//	@name						Authorization
//	@description				Simple token authorization

func main() {
	cfg := config.NewConfig()

	if err := cfg.ValidateAuthJWTSecret(); err != nil {
		fmt.Fprintf(os.Stderr, "refusing to start: %v\n", err)
		os.Exit(1)
	}

	if cfg.UsesDerivedDevelopmentSecret() {
		fmt.Fprintln(os.Stderr, "auth.jwt.secret is not set: using the derived development key; set AUTH_JWT_SECRET for a deployment")
	}

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)
	redisClient := provider.NewRedisClient(cfg)

	repositories := dependency_injection.SetupRepositories(cfg)
	messagings := dependency_injection.SetupMessagings(cfg, repositories)
	caches := dependency_injection.SetupCaches(redisClient)
	emails := dependency_injection.SetupEmails(cfg)

	usecases := dependency_injection.SetupUsecases(cfg, db, caches, messagings, repositories, emails)

	controllers := dependency_injection.SetupControllers(cfg, usecases)
	middlewares := dependency_injection.SetupMiddlewares(cfg, redisClient, usecases)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	otelkit.ValidateAbleToExportSpan()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runHTTPServer(cfg, controllers, middlewares)
}

func runHTTPServer(cfg *config.Config, controllers *dependency_injection.Controllers, middlewares *dependency_injection.Middlewares) {
	app := provider.NewFiber(cfg)
	route.Setup(app, controllers, middlewares)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	go func() {
		<-ctx.Done()
		err := app.Shutdown()
		errkit.PanicIfErr(err)
	}()

	webPort := cfg.GetWebPort()
	fmt.Printf("Go to swagger http://localhost:%s/swagger\n", webPort)
	err := app.Listen(":" + webPort)
	errkit.PanicIfErr(err)
}
