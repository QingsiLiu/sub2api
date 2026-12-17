//go:build integration

package repository

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func newWalletFlowAndVerifier(t *testing.T) (string, string, string) {
	t.Helper()
	var flowBytes, verifierBytes [32]byte
	_, err := rand.Read(flowBytes[:])
	require.NoError(t, err)
	_, err = rand.Read(verifierBytes[:])
	require.NoError(t, err)
	flow := hex.EncodeToString(flowBytes[:])
	verifier := base64.RawURLEncoding.EncodeToString(verifierBytes[:])
	return flow, verifier, service.WalletDigest(verifier)
}

func TestWalletHandoffAffiliateCommitReleaseAndThawImmunity(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepository(integrationEntClient, integrationDB).(*userRepository)
	affRepo := NewAffiliateRepository(integrationEntClient, integrationDB)

	inviter := mustCreateUser(t, integrationEntClient, &service.User{
		Email:        fmt.Sprintf("geili-aff-inviter-%d@example.com", time.Now().UnixNano()),
		PasswordHash: "hash-inviter",
		Role:         service.RoleUser,
		Status:       service.StatusActive,
		Balance:      0,
		Concurrency:  5,
	})
	user := mustCreateUser(t, integrationEntClient, &service.User{
		Email:        fmt.Sprintf("geili-aff-user-%d@example.com", time.Now().UnixNano()),
		PasswordHash: "hash-user",
		Role:         service.RoleUser,
		Status:       service.StatusActive,
		Balance:      25.50,
		Concurrency:  5,
	})

	// Seed inviter link, available affiliate quota ($12.50), frozen quota ($7.25), and a future frozen ledger entry.
	_, err := integrationDB.ExecContext(ctx, `
INSERT INTO user_affiliates (user_id, aff_code, inviter_id, aff_count, aff_quota, aff_frozen_quota, aff_history_quota, created_at, updated_at)
VALUES ($1, $2, NULL, 1, 0, 0, 0, NOW(), NOW())`, inviter.ID, fmt.Sprintf("INV%09d", inviter.ID%1_000_000_000))
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `
INSERT INTO user_affiliates (user_id, aff_code, inviter_id, aff_count, aff_quota, aff_frozen_quota, aff_history_quota, created_at, updated_at)
VALUES ($1, $2, $3, 0, 12.50, 7.25, 19.75, NOW(), NOW())`, user.ID, fmt.Sprintf("USR%09d", user.ID%1_000_000_000), inviter.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, frozen_until, created_at, updated_at)
VALUES ($1, 'accrue', 7.25, $2, NOW() + interval '12 hours', NOW(), NOW())`, user.ID, inviter.ID)
	require.NoError(t, err)

	// 1. Reserve then release must restore both balance and affiliate total ($19.75).
	flow1, verifier1, challenge1 := newWalletFlowAndVerifier(t)
	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "open", Flow: flow1, Challenge: challenge1})
	require.NoError(t, err)
	prev1, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "preview", Flow: flow1, UserID: user.ID})
	require.NoError(t, err)
	require.Equal(t, "25.50000000", prev1.Amount)
	require.Equal(t, "19.75000000", prev1.AffAmount)
	require.Equal(t, inviter.ID, prev1.InviterID)
	require.True(t, prev1.Active)

	appr1, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "approve", Flow: flow1, Proof: prev1.Proof, UserID: user.ID})
	require.NoError(t, err)
	ex1, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "exchange", Flow: flow1, Code: appr1.Code, Verifier: verifier1})
	require.NoError(t, err)
	require.Equal(t, "19.75000000", ex1.AffAmount)
	require.Equal(t, inviter.ID, ex1.InviterID)
	require.True(t, ex1.Active)

	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "reserve", Flow: flow1})
	require.NoError(t, err)
	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "release", Flow: flow1})
	require.NoError(t, err)

	var bal, affAvail, affFrozen float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance::double precision FROM users WHERE id=$1", user.ID).Scan(&bal))
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT aff_quota::double precision, aff_frozen_quota::double precision FROM user_affiliates WHERE user_id=$1", user.ID).Scan(&affAvail, &affFrozen))
	require.InDelta(t, 25.50, bal, 1e-9)
	require.InDelta(t, 19.75, affAvail+affFrozen, 1e-9)

	// Re-freeze a portion to verify natural thaw between approve & reserve still succeeds AND commit prevents double-thaw.
	_, err = integrationDB.ExecContext(ctx, `UPDATE user_affiliates SET aff_quota=12.50, aff_frozen_quota=7.25 WHERE user_id=$1`, user.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `UPDATE user_affiliate_ledger SET frozen_until=NOW() - interval '1 minute' WHERE user_id=$1 AND action='accrue'`, user.ID)
	require.NoError(t, err)

	// 2. Full commit flow with a natural thaw occurring between approve and reserve.
	flow2, verifier2, challenge2 := newWalletFlowAndVerifier(t)
	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "open", Flow: flow2, Challenge: challenge2})
	require.NoError(t, err)
	prev2, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "preview", Flow: flow2, UserID: user.ID})
	require.NoError(t, err)
	appr2, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "approve", Flow: flow2, Proof: prev2.Proof, UserID: user.ID})
	require.NoError(t, err)

	// Thaw occurs mid-flow: total aff_quota + aff_frozen_quota remains $19.75.
	thawed, err := affRepo.ThawFrozenQuota(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 7.25, thawed, 1e-9)

	ex2, err := repo.WalletHandoff(ctx, service.WalletCommand{Action: "exchange", Flow: flow2, Code: appr2.Code, Verifier: verifier2})
	require.NoError(t, err)
	require.Equal(t, "19.75000000", ex2.AffAmount)

	// Add another still-frozen row with matching move to test frozen_until wipe on reserve.
	_, err = integrationDB.ExecContext(ctx, `UPDATE user_affiliates SET aff_quota=14.75, aff_frozen_quota=5.00 WHERE user_id=$1`, user.ID)
	require.NoError(t, err)
	_, err = integrationDB.ExecContext(ctx, `
INSERT INTO user_affiliate_ledger (user_id, action, amount, source_user_id, frozen_until, created_at, updated_at)
VALUES ($1, 'accrue', 5.00, $2, NOW() - interval '1 second', NOW(), NOW())`, user.ID, inviter.ID)
	require.NoError(t, err)

	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "reserve", Flow: flow2})
	require.NoError(t, err)
	_, err = repo.WalletHandoff(ctx, service.WalletCommand{Action: "commit", Flow: flow2})
	require.NoError(t, err)

	// Subsequent thaw must find ZERO frozen entries (no double-payout!).
	thawedAfter, err := affRepo.ThawFrozenQuota(ctx, user.ID)
	require.NoError(t, err)
	require.InDelta(t, 0.0, thawedAfter, 1e-9)

	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance::double precision FROM users WHERE id=$1", user.ID).Scan(&bal))
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT aff_quota::double precision, aff_frozen_quota::double precision FROM user_affiliates WHERE user_id=$1", user.ID).Scan(&affAvail, &affFrozen))
	require.InDelta(t, 0.0, bal, 1e-9)
	require.InDelta(t, 0.0, affAvail, 1e-9)
	require.InDelta(t, 0.0, affFrozen, 1e-9)

	var migrateCount int
	var migrateAmount float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(amount)::double precision, 0) FROM user_affiliate_ledger WHERE user_id=$1 AND action='migrate'`, user.ID).Scan(&migrateCount, &migrateAmount))
	require.Equal(t, 1, migrateCount)
	require.InDelta(t, 19.75, migrateAmount, 1e-9)
}
