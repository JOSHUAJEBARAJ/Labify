package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	token := os.Getenv("SPRITES_TOKEN")
	if token == "" {
		return fmt.Errorf("SPRITES_TOKEN is required")
	}

	ctx := context.Background()
	manager := sandbox.NewManager(token)

	name := fmt.Sprintf(
		"labify-lab-%d",
		time.Now().UnixNano(),
	)

	log.Println("Creating Sprite:", name)

	if err := manager.Create(ctx, name); err != nil {
		return err
	}

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.Background(),
			30*time.Second,
		)
		defer cancel()

		if err := manager.Delete(cleanupCtx, name); err != nil {
			log.Println("Cleanup failed:", err)
		} else {
			log.Println("Sprite deleted:", name)
		}
	}()

	if err := manager.BlockInternet(ctx, name); err != nil {
		return err
	}

	if err := manager.CreateWorkspace(ctx, name); err != nil {
		return err
	}

	return openTerminal(ctx, manager, name)
}

func openTerminal(
	ctx context.Context,
	manager *sandbox.Manager,
	name string,
) error {
	fd := int(os.Stdin.Fd())

	cols, rows, err := term.GetSize(fd)
	if err != nil {
		return err
	}

	oldState, err := term.MakeRaw(fd)
	if err != nil {
		return err
	}

	defer term.Restore(fd, oldState)

	return manager.OpenTerminal(
		ctx,
		name,
		os.Stdin,
		os.Stdout,
		rows,
		cols,
	)
}
