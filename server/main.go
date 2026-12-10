package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ethermeta-org/ultimateAdmin/server/embedded"
	"go.uber.org/zap"
)

const (
	defaultStandaloneAddr    = ":8888"
	defaultStandaloneDataDir = "./data"
	standaloneShutdownWait   = 5 * time.Second
)

func main() {
	addr := flag.String("addr", defaultStandaloneAddr, "HTTP listen address")
	dataDir := flag.String("data-dir", defaultStandaloneDataDir, "SQLite and secret storage directory")
	webDir := flag.String("web-dir", "", "Optional external frontend dist directory")
	flag.Parse()

	logger, _ := zap.NewProduction()
	defer func() { _ = logger.Sync() }()

	inst, err := embedded.New(embedded.Options{
		ListenAddress: *addr,
		DataDir:       *dataDir,
		WebDir:        *webDir,
		Logger:        logger,
		OnFatal: func(err error) {
			logger.Error("fatal admin error", zap.Error(err))
			os.Exit(1)
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "init admin failed: %v\n", err)
		os.Exit(1)
	}
	if err := inst.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "start admin failed: %v\n", err)
		os.Exit(1)
	}
	logger.Info("ultimateAdmin listening", zap.String("addr", inst.Addr()))

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	ctx, cancel := context.WithTimeout(context.Background(), standaloneShutdownWait)
	defer cancel()
	if err := inst.Stop(ctx); err != nil {
		logger.Error("stop admin error", zap.Error(err))
		os.Exit(1)
	}
}
