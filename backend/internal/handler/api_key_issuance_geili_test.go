package handler

import (
	"encoding/json"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestAPIKeyIssuanceProjectionGeili(t *testing.T) {
	const raw = "sk-one-time-fixture-a43b"
	k := &service.APIKey{ID: 23, Key: raw}
	saved := dto.APIKeyFromService(k)
	require.NotContains(t, saved.Key, raw)
	fresh := projectIssuedKeyGeili(saved, raw, false).(*dto.APIKey)
	require.Equal(t, raw, fresh.Key)
	require.NotSame(t, fresh, saved)
	for _, data := range []any{k, saved, projectIssuedKeyGeili(saved, raw, true), projectIssuedKeyGeili(map[string]any{"key": raw, "id": 23}, "", true)} {
		b, err := json.Marshal(data)
		require.NoError(t, err)
		require.NotContains(t, string(b), raw)
	}
}
