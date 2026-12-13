package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/outbound/repository"
	"github.com/Hidayathamir/karcisdotcom/internal/provider"
	"github.com/Hidayathamir/karcisdotcom/internal/usecase/bookingusecase"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/telemetry"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()

	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	var bookingRepo repository.BookingRepository
	bookingRepo = repository.NewBookingRepository(cfg)
	bookingRepo = repository.NewBookingRepositoryMwLogger(bookingRepo)

	var flightFareRepo repository.FlightFareRepository
	flightFareRepo = repository.NewFlightFareRepository(cfg)
	flightFareRepo = repository.NewFlightFareRepositoryMwLogger(flightFareRepo)

	var bookingPassengerRepo repository.BookingPassengerRepository
	bookingPassengerRepo = repository.NewBookingPassengerRepository(cfg)
	bookingPassengerRepo = repository.NewBookingPassengerRepositoryMwLogger(bookingPassengerRepo)

	var fareClassRepo repository.FareClassRepository
	fareClassRepo = repository.NewFareClassRepository(cfg)
	fareClassRepo = repository.NewFareClassRepositoryMwLogger(fareClassRepo)

	var bookingUsecase bookingusecase.BookingUsecase
	bookingUsecase = bookingusecase.NewBookingUsecase(cfg, db, bookingRepo, flightFareRepo, bookingPassengerRepo, fareClassRepo)
	bookingUsecase = bookingusecase.NewBookingUsecaseMwLogger(bookingUsecase)

	stopTraceProvider := telemetry.InitTraceProvider(cfg)
	defer stopTraceProvider()

	stopLogProvider := telemetry.InitLogProvider(cfg)
	defer stopLogProvider()

	runExpiry(cfg, bookingUsecase)
}

func runExpiry(cfg *config.Config, usecase bookingusecase.BookingUsecase) {
	ctx, cancel := context.WithCancel(context.Background())
	wg := &sync.WaitGroup{}

	logkit.Logger.Info("starting booking hold expiry worker")

	interval := time.Duration(cfg.GetBookingExpirySweepIntervalSeconds()) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-ticker.C:
				expired, err := usecase.ExpireHolds(ctx, time.Now().UTC(), cfg.GetBookingExpiryBatchSize())
				if err != nil {
					logkit.Logger.WithContext(ctx).WithError(err).Error("booking hold expiry failed")
				} else if expired > 0 {
					logkit.Logger.WithContext(ctx).WithField("expired", expired).Info("expired booking holds")
				}
			case <-ctx.Done():
				expired, err := usecase.ExpireHolds(context.Background(), time.Now().UTC(), cfg.GetBookingExpiryBatchSize())
				if err != nil {
					logkit.Logger.WithError(err).Error("booking hold final expiry failed")
				} else if expired > 0 {
					logkit.Logger.WithField("expired", expired).Info("expired booking holds (final)")
				}
				return
			}
		}
	}()

	terminateSignals := make(chan os.Signal, 1)
	signal.Notify(terminateSignals, syscall.SIGINT, syscall.SIGTERM)

	s := <-terminateSignals
	logkit.Logger.Info("Got one of stop signals, shutting down booking expiry, SIGNAL NAME :", s)

	logkit.Logger.Info("canceling")
	cancel()
	logkit.Logger.Info("canceled")

	logkit.Logger.Info("wait for all expiry cycle to finish")
	wg.Wait()
	logkit.Logger.Info("done waiting")

	logkit.Logger.Info("end process of booking expiry")
}
