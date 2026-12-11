package main

import (
	"github.com/Hidayathamir/karcisdotcom/internal/config"
	"github.com/Hidayathamir/karcisdotcom/internal/provider"
	"github.com/Hidayathamir/karcisdotcom/pkg/logkit"
	"github.com/Hidayathamir/karcisdotcom/pkg/seed"
	"github.com/Hidayathamir/karcisdotcom/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()
	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	seed.Seed(cfg, db)
}
