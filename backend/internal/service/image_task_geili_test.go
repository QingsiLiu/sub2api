package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestImageTaskCompleteWithOutcomeGeili(t *testing.T) {
	owner := ImageTaskOwner{UserID: 4974, APIKeyID: 7818}
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	result := json.RawMessage(`{"created":123,"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString(pngBytes) + `"}]}`)

	t.Run("offload_succeeds_returns_completed_true", func(t *testing.T) {
		store := &imageTaskMemoryStore{}
		uploader := NewImageResultUploader(&geiliStubImageStorage{}, "images/", 1024, nil)
		svc := NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
		created, err := svc.Create(context.Background(), owner)
		require.NoError(t, err)

		completed, err := svc.CompleteWithOutcome(context.Background(), created.ID, http.StatusOK, result)
		require.NoError(t, err)
		require.True(t, completed)

		got, err := svc.Get(context.Background(), owner, created.ID)
		require.NoError(t, err)
		require.Equal(t, ImageTaskStatusCompleted, got.Status)
		require.Contains(t, got.ImageURL, "https://cdn.example.test/images/"+created.ID)
	})

	t.Run("offload_failure_marks_failed_and_returns_completed_false", func(t *testing.T) {
		store := &imageTaskMemoryStore{}
		uploader := NewImageResultUploader(&geiliStubImageStorage{saveErr: errors.New("r2 auth failed")}, "images/", 1024, nil)
		svc := NewImageTaskServiceWithUploader(store, uploader, time.Hour, time.Minute)
		created, err := svc.Create(context.Background(), owner)
		require.NoError(t, err)

		completed, err := svc.CompleteWithOutcome(context.Background(), created.ID, http.StatusOK, result)
		require.NoError(t, err)
		require.False(t, completed)

		got, err := svc.Get(context.Background(), owner, created.ID)
		require.NoError(t, err)
		require.Equal(t, ImageTaskStatusFailed, got.Status)
		require.Equal(t, http.StatusBadGateway, got.HTTPStatus)
		require.Contains(t, string(got.Error), "failed to store generated image to object storage")
	})

	t.Run("invalid_json_returns_completed_false", func(t *testing.T) {
		store := &imageTaskMemoryStore{}
		svc := NewImageTaskServiceWithUploader(store, nil, time.Hour, time.Minute)
		created, err := svc.Create(context.Background(), owner)
		require.NoError(t, err)

		completed, err := svc.CompleteWithOutcome(context.Background(), created.ID, http.StatusOK, json.RawMessage(`not-json`))
		require.NoError(t, err)
		require.False(t, completed)

		got, err := svc.Get(context.Background(), owner, created.ID)
		require.NoError(t, err)
		require.Equal(t, ImageTaskStatusFailed, got.Status)
	})

	t.Run("store_save_failure_returns_completed_false_and_error", func(t *testing.T) {
		store := &imageTaskMemoryStore{}
		svc := NewImageTaskServiceWithUploader(store, nil, time.Hour, time.Minute)
		created, err := svc.Create(context.Background(), owner)
		require.NoError(t, err)

		store.saveErr = errors.New("redis write failed")
		completed, err := svc.CompleteWithOutcome(context.Background(), created.ID, http.StatusOK, json.RawMessage(`{"data":[{"url":"https://example.test/a.png"}]}`))
		require.ErrorIs(t, err, ErrImageTaskUnavailable)
		require.False(t, completed)
	})
}
