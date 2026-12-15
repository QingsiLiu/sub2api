package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAPIKeyVerifierCacheIdentityGeili(t *testing.T) {
	s := &APIKeyService{}
	raw := "sk-test-key-random-test-only"
	record := StoredAPIKeyGeili(raw)
	require.Equal(t, s.authCacheKey(raw), s.authCacheKey(record))
	require.Equal(t, MaskAPIKeyGeili(raw), MaskAPIKeyGeili(record))
	_, err := s.GetByKey(context.Background(), record)
	require.ErrorIs(t, err, ErrAPIKeyNotFound)
}
