//go:build unit

package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestIsCheckConstraintViolation(t *testing.T) {
	usersErr := &pq.Error{Code: "23514", Constraint: "users_check"}
	keysErr := &pq.Error{Code: "23514", Constraint: "api_keys_check"}
	uniqueErr := &pq.Error{Code: "23505", Constraint: "users_check"}

	require.True(t, isCheckConstraintViolation(usersErr, "users_check"))
	require.True(t, isCheckConstraintViolation(fmt.Errorf("ent: constraint failed: %w", usersErr), "users_check"))
	require.False(t, isCheckConstraintViolation(usersErr, "api_keys_check"))
	require.False(t, isCheckConstraintViolation(uniqueErr, "users_check"))
	require.True(t, isCheckConstraintViolation(keysErr, "api_keys_check"))
	require.True(t, isCheckConstraintViolation(errors.New(`pq: new row for relation "api_keys" violates check constraint "api_keys_check"`), "api_keys_check"))
	require.False(t, isCheckConstraintViolation(errors.New("unrelated error"), "users_check"))
}

func TestSanitizeUsageLogVarcharFieldsGeili(t *testing.T) {
	longPrompt := "interior of a tiny old Chinese antique shop at night, wooden shelves crowded with dusty porcelain vases"
	longCN := strings.Repeat("古董店", 20)
	shortSize := "1024x1536"
	longImgSize := "ultra-wide-2048x1024"

	log := &service.UsageLog{
		ImageInputSize:  &longPrompt,
		ImageOutputSize: &longCN,
		ImageSize:       &longImgSize,
	}
	sanitizeUsageLogVarcharFieldsGeili(log)

	require.Equal(t, 32, utf8.RuneCountInString(*log.ImageInputSize))
	require.Equal(t, 32, utf8.RuneCountInString(*log.ImageOutputSize))
	require.True(t, utf8.ValidString(*log.ImageOutputSize))
	require.Equal(t, 10, utf8.RuneCountInString(*log.ImageSize))

	unchanged := &service.UsageLog{ImageOutputSize: &shortSize}
	sanitizeUsageLogVarcharFieldsGeili(unchanged)
	require.Equal(t, "1024x1536", *unchanged.ImageOutputSize)
}

func TestApplyUsageBillingEffectsGeili_MigratedDoneSkipsBalanceWrite(t *testing.T) {
	ctx := context.Background()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	mock.ExpectBegin()
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	mock.ExpectQuery(`(?s)SELECT u\.geili_wallet_flow.*FROM users u.*JOIN geili_wallet_flows f.*f\.phase = 'done'.*FOR SHARE OF u, f`).
		WithArgs(int64(815)).
		WillReturnRows(sqlmock.NewRows([]string{"geili_wallet_flow"}).AddRow("flow-815-done"))
	mock.ExpectCommit()

	res := &service.UsageBillingApplyResult{Applied: true}
	err = (&usageBillingRepository{db: db}).applyUsageBillingEffectsGeili(ctx, tx, &service.UsageBillingCommand{
		UserID:      815,
		APIKeyID:    9041,
		RequestID:   "client:test-migrated-done",
		BalanceCost: 0.086085,
	}, res, true)
	require.NoError(t, err)
	require.NotNil(t, res.NewBalance)
	require.InDelta(t, 0.0, *res.NewBalance, 1e-9)
	require.True(t, res.BalanceOverdrafted)
	require.NoError(t, tx.Commit())
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestLookupCommittedWalletFlowGeili_ReservedReturnsFalse(t *testing.T) {
	ctx := context.Background()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	// A 'reserved' flow does not match phase='done', so lookup returns false and worker retries.
	mock.ExpectQuery(`(?s)SELECT u\.geili_wallet_flow.*FROM users u.*JOIN geili_wallet_flows f.*f\.phase = 'done'`).
		WithArgs(int64(815)).
		WillReturnError(sql.ErrNoRows)

	flowID, done, err := lookupCommittedWalletFlowGeili(ctx, db, 815)
	require.NoError(t, err)
	require.False(t, done)
	require.Empty(t, flowID)
	require.NoError(t, mock.ExpectationsWereMet())
}
