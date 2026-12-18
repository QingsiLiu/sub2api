package service

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrWalletConflict = errors.New("wallet changed or unavailable")
	ErrWalletMigrated = infraerrors.Forbidden("WALLET_MIGRATED", "balance has been migrated to geiliapi.com; please recharge on the new site")
)

// WalletMigrationChecker reports whether a user's old-site wallet balance has
// been locked or migrated by a Geili wallet handoff flow.
type WalletMigrationChecker interface {
	IsWalletMigrated(ctx context.Context, userID int64) (bool, error)
}

func isUserWalletMigrated(ctx context.Context, repo UserRepository, userID int64) (bool, error) {
	checker, ok := repo.(WalletMigrationChecker)
	if !ok || userID <= 0 {
		return false, nil
	}
	return checker.IsWalletMigrated(ctx, userID)
}

// Browser actions are always scoped to the authenticated subject. Only the
// authenticated peer may exchange codes, reserve, acknowledge or release funds.
type WalletCommand struct {
	Action        string
	Flow          string
	Challenge     string
	Target        string
	TargetBalance string
	Code          string
	Verifier      string
	Proof         string
	UserID        int64
}
type WalletResult struct {
	Source        int64
	Email         string
	Amount        string
	AffAmount     string
	InviterID     int64
	Active        bool
	Target        string
	TargetBalance string
	Proof         string
	Code          string
}
type WalletRepository interface {
	WalletHandoff(context.Context, WalletCommand) (WalletResult, error)
}

func WalletDigest(s string) string {
	h := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

func (s *UserService) WalletHandoff(ctx context.Context, cmd WalletCommand) (WalletResult, error) {
	repo, ok := s.userRepo.(WalletRepository)
	if !ok {
		return WalletResult{}, errors.New("wallet storage unavailable")
	}
	result, err := repo.WalletHandoff(ctx, cmd)
	if err == nil && result.Source > 0 && (cmd.Action == "reserve" || cmd.Action == "release" || cmd.Action == "commit") {
		cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if s.authCacheInvalidator != nil {
			s.authCacheInvalidator.InvalidateAuthCacheByUserID(cacheCtx, result.Source)
		}
		if s.billingCache != nil {
			err = s.billingCache.InvalidateUserBalance(cacheCtx, result.Source)
		}
	}
	return result, err
}
