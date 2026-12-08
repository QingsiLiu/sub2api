package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type backupHandlerSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
}

func (r *backupHandlerSettingRepo) Get(context.Context, string) (*service.Setting, error) {
	return nil, nil
}
func (r *backupHandlerSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.values[key], nil
}
func (r *backupHandlerSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}
func (r *backupHandlerSettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *backupHandlerSettingRepo) SetMultiple(context.Context, map[string]string) error { return nil }
func (r *backupHandlerSettingRepo) GetAll(context.Context) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *backupHandlerSettingRepo) Delete(context.Context, string) error { return nil }

type backupHandlerEncryptor struct{}

func (backupHandlerEncryptor) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}
func (backupHandlerEncryptor) Decrypt(ciphertext string) (string, error) {
	rest, ok := strings.CutPrefix(ciphertext, "enc:")
	if !ok {
		return "", errors.New("not encrypted")
	}
	return rest, nil
}

type backupHandlerNoopStorage struct{}

func (backupHandlerNoopStorage) Save(context.Context, string, string, []byte) (string, error) {
	return "https://cdn.example.test/object.png", nil
}

func TestBackupHandlerUpdateS3ConfigRefreshesReusedImageStorageGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := &backupHandlerSettingRepo{values: map[string]string{}}
	encryptor := backupHandlerEncryptor{}
	backupSvc := service.NewBackupService(repo, &config.Config{
		Totp: config.TotpConfig{EncryptionKeyConfigured: true},
	}, encryptor, nil, nil)

	var built []config.ImageStorageConfig
	factory := func(_ context.Context, cfg *config.ImageStorageConfig) (service.ImageStorage, error) {
		built = append(built, *cfg)
		return backupHandlerNoopStorage{}, nil
	}
	imageStorageSvc := service.NewImageStorageSettingService(repo, encryptor, backupSvc, factory, config.ImageStorageConfig{})
	h := NewBackupHandler(backupSvc, nil, imageStorageSvc)

	router := gin.New()
	router.PUT("/api/v1/admin/backup/s3-config", h.UpdateS3Config)

	putS3 := func(ak, sk string) *httptest.ResponseRecorder {
		payload, err := json.Marshal(service.BackupS3Config{
			Endpoint:        "https://acct.r2.cloudflarestorage.com",
			Region:          "auto",
			Bucket:          "geili-bucket",
			AccessKeyID:     ak,
			SecretAccessKey: sk,
			Prefix:          "backups/",
		})
		require.NoError(t, err)
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/backup/s3-config", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	require.Equal(t, http.StatusOK, putS3("bad-ak", "bad-sk").Code)
	_, err := imageStorageSvc.Update(context.Background(), service.ImageStorageSettings{
		Enabled:       true,
		ReuseBackupS3: true,
		Prefix:        "images/",
	})
	require.NoError(t, err)

	resolve := imageStorageSvc.Resolver()
	_, enabled := resolve()
	require.True(t, enabled)
	require.Len(t, built, 1)
	require.Equal(t, "bad-ak", built[0].AccessKeyID)

	// Admin updates backup S3 config via HTTP endpoint; image storage must pick up
	// the new credentials immediately without re-saving image storage settings.
	require.Equal(t, http.StatusOK, putS3("good-ak", "good-sk").Code)
	_, enabled = resolve()
	require.True(t, enabled)
	require.Len(t, built, 2)
	require.Equal(t, "good-ak", built[1].AccessKeyID)
	require.Equal(t, "good-sk", built[1].SecretAccessKey)
}
