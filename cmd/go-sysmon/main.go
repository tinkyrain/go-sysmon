package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/tinkyrain/go-sysmon/v2/internal/app"
	"github.com/tinkyrain/go-sysmon/v2/internal/config"
	"github.com/tinkyrain/go-sysmon/v2/internal/metrics"
	"github.com/tinkyrain/go-sysmon/v2/internal/statfs"
	"github.com/tinkyrain/go-sysmon/v2/internal/ui"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(versionString())
		return
	}

	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "go-sysmon error:", err)
		os.Exit(1)
	}
}

func run() error {
	// Context with stop notify
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop() // stop necessary for collect context resources

	configFile, err := config.DefaultPath()
	if err != nil {
		return err
	}

	cfg, err := config.Load(configFile)
	if err != nil {
		return err
	}

	collector := metrics.New(cfg.ProcRoot, statfs.Read)

	renderer, err := ui.New()
	if err != nil {
		return err
	}
	defer renderer.Close()

	return app.Run(ctx, cfg, renderer, collector.Collect)
}

func versionString() string {
	v, c, d := version, commit, date
	if v == "dev" {
		if info, ok := debug.ReadBuildInfo(); ok {
			if info.Main.Version != "" && info.Main.Version != "(devel)" {
				v = info.Main.Version
			}
			for _, s := range info.Settings {
				switch s.Key {
				case "vcs.revision":
					c = s.Value
				case "vcs.time":
					d = s.Value
				}
			}
		}
	}
	return fmt.Sprintf("go-sysmon %s (commit %s, built %s)", v, c, d)
}
