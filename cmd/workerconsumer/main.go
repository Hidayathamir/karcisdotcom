package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/dependency_injection"
	"github.com/Hidayathamir/karcisdotcom/internal/inbound/messaging/route"
	"github.com/Hidayathamir/karcisdotcom/internal/provider"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/otelkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)
	s3Client := provider.NewAWSS3Client(cfg)
	producer := provider.NewKafkaClientProducer(cfg)
	redisClient := provider.NewRedisClient(cfg)
	elasticsearchClient := provider.NewElasticsearchClient(cfg)

	repositories := dependency_injection.SetupRepositories(cfg)
	messagings := dependency_injection.SetupMessagings(cfg, repositories)
	caches := dependency_injection.SetupCaches(redisClient)
	searches := dependency_injection.SetupSearches(elasticsearchClient)
	storages := dependency_injection.SetupStorages(cfg, s3Client)
	emails := dependency_injection.SetupEmails(cfg)

	usecases := dependency_injection.SetupUsecases(cfg, db, caches, messagings, repositories, searches, storages, emails)

	consumers := dependency_injection.SetupConsumers(cfg, usecases, emails)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	otelkit.ValidateAbleToExportSpan()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runConsumers(cfg, producer, consumers, usecases)
}

func runConsumers(cfg *config.Config, producer *kgo.Client, consumers *dependency_injection.Consumers, usecases *dependency_injection.Usecases) {
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting worker service")

	route.Setup(ctx, cfg, producer, consumers, usecases, wg)

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logkit.Logger.Info("Got one of stop signals, shutting down worker gracefully, SIGNAL NAME :", s)

	logkit.Logger.Info("canceling")
	cancel()
	logkit.Logger.Info("canceled")

	logkit.Logger.Info("wait for all consumer to finish processing")
	wg.Wait()
	logkit.Logger.Info("done waiting")

	logkit.Logger.Info("end process of worker")
}
