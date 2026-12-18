package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Trytonottry/ofn/internal/node"
)

func main() {
	configPath := flag.String("config", "/etc/ofn/ofnd.json", "path to the OFN node JSON configuration")
	check := flag.Bool("check", false, "validate configuration, TLS keys, and metadata state, then exit")
	flag.Parse()

	loaded, err := node.LoadConfig(*configPath)
	if err != nil {
		fatal("load configuration", err)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	instance, err := node.New(loaded, logger)
	if err != nil {
		fatal("initialize node", err)
	}
	if *check {
		fmt.Println("configuration and local state are valid")
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := instance.Run(ctx); err != nil {
		fatal("run node", err)
	}
}

func fatal(operation string, err error) {
	fmt.Fprintf(os.Stderr, "ofnd: %s: %v\n", operation, err)
	os.Exit(1)
}
