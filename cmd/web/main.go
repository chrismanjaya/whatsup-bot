package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"whatsupbot/internal/config"
	"whatsupbot/internal/util"
)

func main() {
	ctx := context.Background()

	// setup logger
	util.SetupLogger()

	// load config
	cfg, err := config.LoadWeb()
	if err != nil {
		util.Fatal("load config failed", err)
	}

	// build server
	handler, err := Build(ctx, cfg)
	if err != nil {
		util.Fatal("build app failed", err)
	}

	// shutdown on signal
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		if err := handler.Shutdown(ctx); err != nil {
			util.LogError("shutdown web failed", err)
		}
	}()

	fmt.Printf("Website is running on %s. Press Ctrl+C to exit.\n", cfg.URL)

	if err := handler.Serve(); err != nil {
		util.Fatal("serve web failed", err)
	}
}
