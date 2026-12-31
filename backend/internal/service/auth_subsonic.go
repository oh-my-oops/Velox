package service

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/oh-my-oops/velox/internal/auth"
	"github.com/oh-my-oops/velox/internal/model"
	"github.com/oh-my-oops/velox/internal/repository"
)

var (
	// ErrSubsonicBadCredentials: unknown user or wrong password/token.
	ErrSubsonicBadCredentials = errors.New("wrong username or password")
	// ErrSubsonicNoPassword: the user hasn't signed in to Velox since Subsonic
	// support arrived, so the server can't check a token yet.
	ErrSubsonicNoPassword = errors.New("sign in to Velox once (web or app) to enable Subsonic for this account")
)

// rememberSubsonicPassword keeps password sealed for Subsonic clients. A
// failure is logged, never returned: it must not block the Velox sign in.
func (s *AuthService) rememberSubsonicPassword(ctx context.Context, userID int64, password string) {
	if s.subsonicBox == nil {
		return
	}
	if current, err := s.userRepo.GetSubsonicPassword(ctx, userID); err == nil && current != "" {
		if plain, err := s.subsonicBox.Open(current); err == nil && plain == password {
			return
		}
	}
	sealed, err := s.subsonicBox.Seal(password)
	if err == nil {
		err = s.userRepo.SetSubsonicPassword(ctx, userID, sealed)
	}
	if err != nil {
		slog.Warn("storing subsonic password", "user_id", userID, "error", err)
	}
}

// SubsonicUser checks the credentials of a Subsonic request: u with t =
// md5(password + s), or u with p (plain, or "enc:" + hex).
func (s *AuthService) SubsonicUser(ctx context.Context, username, token, salt, password string) (*model.User, error) {
	if s.subsonicBox == nil {
		return nil, fmt.Errorf("subsonic box not set")
	}
	user, err := s.userRepo.GetByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
	if errors.Is(err, repository.ErrNotFound) {
		return nil, ErrSubsonicBadCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("fetching user: %w", err)
	}

	if token == "" {
		if hexPass, ok := strings.CutPrefix(password, "enc:"); ok {
			b, decodeErr := hex.DecodeString(hexPass)
			if decodeErr != nil {
				return nil, ErrSubsonicBadCredentials
			}
			password = string(b)
		}
		if password == "" || !auth.CheckPassword(user.PasswordHash, password) {
			return nil, ErrSubsonicBadCredentials
		}
		s.rememberSubsonicPassword(ctx, user.ID, password)
		return user, nil
	}

	sealed, err := s.userRepo.GetSubsonicPassword(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("fetching subsonic password: %w", err)
	}
	if sealed == "" {
		return nil, ErrSubsonicNoPassword
	}
	plain, err := s.subsonicBox.Open(sealed)
	if err != nil {
		// Sealed with another key (the key file was replaced).
		return nil, ErrSubsonicNoPassword
	}
	sum := md5.Sum([]byte(plain + salt))
	want := hex.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(want), []byte(strings.ToLower(token))) != 1 {
		return nil, ErrSubsonicBadCredentials
	}
	return user, nil
}
