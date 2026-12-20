package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"art-in-terminal/internal/gallery"
	"art-in-terminal/internal/viewer"

	"github.com/gdamore/tcell/v2"
)

func defaultModels() string {
	const relative = "assets/models"
	if info, err := os.Stat(relative); err == nil && info.IsDir() {
		return relative
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), relative)
	}
	return relative
}

func run() error {
	root := flag.String("models", defaultModels(), "directory containing model packages")
	name := flag.String("model", "", "initial model name or directory ID")
	list := flag.Bool("list", false, "list installed models without opening the terminal")
	flag.Parse()
	entries, err := gallery.Discover(*root)
	if err != nil {
		return err
	}
	if *list {
		for _, entry := range entries {
			fmt.Printf("%s\t%s\t%s\t%s\n", filepath.Base(entry.Directory), entry.Name, entry.License, entry.Source)
		}
		return nil
	}
	initial := 0
	if *name != "" {
		initial = -1
		for i, entry := range entries {
			if filepath.Base(entry.Directory) == *name || entry.Name == *name {
				initial = i
				break
			}
		}
		if initial < 0 {
			return fmt.Errorf("unknown model %q (use -list)", *name)
		}
	}
	app, err := viewer.New(entries, initial)
	if err != nil {
		return err
	}
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx, screen)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "art-in-terminal:", err)
		os.Exit(1)
	}
}
