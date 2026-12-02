package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/oh-my-oops/velox/internal/config"
	"github.com/oh-my-oops/velox/internal/database"
	"github.com/oh-my-oops/velox/internal/repository"
	"github.com/oh-my-oops/velox/internal/service"
)

// runResetPassword handles `velox reset-password <username>`, the way back in
// for an admin who forgot their password: it prints a new random password.
func runResetPassword() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "Usage: velox reset-password <username>")
		os.Exit(1)
	}
	username := os.Args[2]

	cfg := config.Load()
	// database.Open would create an empty database where there is none, so say
	// where we looked instead (inside Docker, VELOX_DATA_DIR may be unset).
	if _, err := os.Stat(cfg.DatabasePath); err != nil {
		log.Fatalf("no Velox database at %s: set VELOX_DATA_DIR to the server's data folder", cfg.DatabasePath)
	}
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	password, err := resetPassword(context.Background(), db, username)
	if err != nil {
		log.Fatalf("reset password: %v", err)
	}
	fmt.Printf("New password for %s: %s\nSign in with it, then change it under Settings → Security.\n", username, password)
}

// resetPassword gives the user a new random password, signs them out on every
// device and returns the password.
func resetPassword(ctx context.Context, db *sql.DB, username string) (string, error) {
	userRepo := repository.NewUserRepo(db)
	user, err := userRepo.GetByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
	if errors.Is(err, repository.ErrNotFound) {
		return "", fmt.Errorf("no user named %q", username)
	}
	if err != nil {
		return "", fmt.Errorf("find user %q: %w", username, err)
	}

	// 12 base32 characters (60 bits) are plenty for a password that gets
	// changed right away, and short enough to type on a TV remote.
	password := strings.ToLower(rand.Text()[:12])
	// ResetPassword needs no JWT manager.
	authSvc := service.NewAuthService(userRepo, repository.NewRefreshTokenRepo(db), repository.NewSessionRepo(db), nil, db)
	if err := authSvc.ResetPassword(ctx, user.ID, password); err != nil {
		return "", err
	}
	return password, nil
}
