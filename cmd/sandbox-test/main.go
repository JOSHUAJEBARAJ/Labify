package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/JOSHUAJEBARAJ/Labify/internal/sandbox"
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
			return
		}

		log.Println("Sprite deleted:", name)
	}()

	log.Println("Sprite created successfully")

	output, err := manager.Exec(ctx, name, "uname", "-a")
	if err != nil {
		return err
	}

	fmt.Println(output)

	output, err = manager.Exec(ctx, name, "hostname")
	if err != nil {
		return err
	}

	fmt.Println(output)

	// installing pakcages

	log.Println("Allowing package repositories")

	if err := manager.AllowPackageRepositories(ctx, name); err != nil {
		return err
	}

	if err := manager.InstallPackages(
		ctx,
		name,
		[]string{"sqlite3"},
	); err != nil {
		return err
	}

	output, err = manager.Exec(
		ctx,
		name,
		"sqlite3",
		"--version",
	)
	if err != nil {
		return err
	}

	fmt.Println("SQLite version:", output)

	log.Println("Blocking internet access")

	if err := manager.BlockInternet(ctx, name); err != nil {
		return err
	}

	output, err = manager.Exec(
		ctx,
		name,
		"curl",
		"-fsS",
		"--max-time", "10",
		"https://example.com",
	)

	if err == nil {
		return fmt.Errorf("internet access unexpectedly succeeded")
	}

	log.Printf("External request failed: %s (%v)", output, err)

	return nil
}
