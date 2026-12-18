//go:build unit

package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type walletMigrationStubUserRepo struct {
	UserRepository
	migrated bool
	err      error
}

func (s *walletMigrationStubUserRepo) IsWalletMigrated(_ context.Context, _ int64) (bool, error) {
	return s.migrated, s.err
}

func TestIsUserWalletMigrated(t *testing.T) {
	ctx := context.Background()

	migrated, err := isUserWalletMigrated(ctx, &walletMigrationStubUserRepo{migrated: true}, 42)
	require.NoError(t, err)
	require.True(t, migrated)

	migrated, err = isUserWalletMigrated(ctx, &walletMigrationStubUserRepo{migrated: false}, 42)
	require.NoError(t, err)
	require.False(t, migrated)

	sentinel := errors.New("db offline")
	_, err = isUserWalletMigrated(ctx, &walletMigrationStubUserRepo{err: sentinel}, 42)
	require.ErrorIs(t, err, sentinel)

	migrated, err = isUserWalletMigrated(ctx, nil, 42)
	require.NoError(t, err)
	require.False(t, migrated)
}

func TestAPIKeyUpdate_RetiredKeyRejectsReEnableButAllowsNameEdit(t *testing.T) {
	active := StatusActive
	inactive := "inactive"
	name := "renamed-retired"

	t.Run("rejects setting status active on retired key", func(t *testing.T) {
		svc, repo := newUpdateFieldsAPIKeyService(&APIKey{
			ID:           9007,
			UserID:       3815,
			Key:          "sk-retired",
			Name:         "scz",
			Status:       StatusAPIKeyDisabled,
			GeiliRetired: true,
		})
		_, err := svc.Update(context.Background(), 9007, 3815, UpdateAPIKeyRequest{Status: &active})
		require.ErrorIs(t, err, ErrAPIKeyRetired)
		require.Empty(t, repo.updateFields)
	})

	t.Run("rejects setting status inactive on retired key", func(t *testing.T) {
		svc, repo := newUpdateFieldsAPIKeyService(&APIKey{
			ID:           9007,
			UserID:       3815,
			Key:          "sk-retired",
			Name:         "scz",
			Status:       StatusAPIKeyDisabled,
			GeiliRetired: true,
		})
		_, err := svc.Update(context.Background(), 9007, 3815, UpdateAPIKeyRequest{Status: &inactive})
		require.ErrorIs(t, err, ErrAPIKeyRetired)
		require.Empty(t, repo.updateFields)
	})

	t.Run("allows editing name on retired key when status unchanged", func(t *testing.T) {
		svc, repo := newUpdateFieldsAPIKeyService(&APIKey{
			ID:           9007,
			UserID:       3815,
			Key:          "sk-retired",
			Name:         "scz",
			Status:       StatusAPIKeyDisabled,
			GeiliRetired: true,
		})
		updated, err := svc.Update(context.Background(), 9007, 3815, UpdateAPIKeyRequest{Name: &name})
		require.NoError(t, err)
		require.Equal(t, name, updated.Name)
		require.Equal(t, []APIKeyUpdateFields{{Name: true}}, repo.updateFields)
	})
}
