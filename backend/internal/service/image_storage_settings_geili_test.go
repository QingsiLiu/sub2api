package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type geiliImageSettingRepo struct {
	mu     sync.Mutex
	values map[string]string
}

func (r *geiliImageSettingRepo) Get(context.Context, string) (*Setting, error) { return nil, nil }
func (r *geiliImageSettingRepo) GetValue(_ context.Context, key string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.values[key], nil
}
func (r *geiliImageSettingRepo) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}
func (r *geiliImageSettingRepo) GetMultiple(context.Context, []string) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *geiliImageSettingRepo) SetMultiple(context.Context, map[string]string) error { return nil }
func (r *geiliImageSettingRepo) GetAll(context.Context) (map[string]string, error) {
	return map[string]string{}, nil
}
func (r *geiliImageSettingRepo) Delete(context.Context, string) error { return nil }

type geiliReversibleEncryptor struct{}

func (geiliReversibleEncryptor) Encrypt(plaintext string) (string, error) {
	return "enc:" + plaintext, nil
}
func (geiliReversibleEncryptor) Decrypt(ciphertext string) (string, error) {
	rest, ok := strings.CutPrefix(ciphertext, "enc:")
	if !ok {
		return "", errors.New("not encrypted")
	}
	return rest, nil
}

type geiliStubImageStorage struct {
	saveErr error
}

func (s *geiliStubImageStorage) Save(_ context.Context, key, _ string, _ []byte) (string, error) {
	if s.saveErr != nil {
		return "", s.saveErr
	}
	return "https://cdn.example.test/" + key, nil
}

func TestBackupUpdateS3ConfigInvalidatesImageStorageCacheGeili(t *testing.T) {
	repo := &geiliImageSettingRepo{values: map[string]string{}}
	encryptor := geiliReversibleEncryptor{}
	backup := NewBackupService(repo, &config.Config{
		Totp: config.TotpConfig{EncryptionKeyConfigured: true},
	}, encryptor, nil, nil)

	var built []config.ImageStorageConfig
	factory := func(_ context.Context, cfg *config.ImageStorageConfig) (ImageStorage, error) {
		built = append(built, *cfg)
		return &geiliStubImageStorage{}, nil
	}
	imageStorage := NewImageStorageSettingService(repo, encryptor, backup, factory, config.ImageStorageConfig{})
	ctx := context.Background()

	_, err := backup.UpdateS3Config(ctx, BackupS3Config{
		Endpoint:        "https://acct.r2.cloudflarestorage.com",
		Region:          "auto",
		Bucket:          "geili-bucket",
		AccessKeyID:     "stale-ak",
		SecretAccessKey: "stale-sk",
		Prefix:          "backups/",
	})
	require.NoError(t, err)

	_, err = imageStorage.Update(ctx, ImageStorageSettings{
		Enabled:       true,
		ReuseBackupS3: true,
		Prefix:        "images/",
	})
	require.NoError(t, err)

	// Populate cached uploader with the initial backup credentials.
	resolve := imageStorage.Resolver()
	u1, enabled := resolve()
	require.True(t, enabled)
	require.NotNil(t, u1)
	require.Len(t, built, 1)
	require.Equal(t, "stale-ak", built[0].AccessKeyID)
	require.Equal(t, "stale-sk", built[0].SecretAccessKey)

	// Cached resolution does not rebuild.
	u1Again, enabled := resolve()
	require.True(t, enabled)
	require.Same(t, u1, u1Again)
	require.Len(t, built, 1)

	// Rejected S3 update (SSRF loopback endpoint) must NOT invalidate the healthy cache.
	_, err = backup.UpdateS3Config(ctx, BackupS3Config{
		Endpoint:        "http://127.0.0.1:9000",
		Bucket:          "geili-bucket",
		AccessKeyID:     "evil-ak",
		SecretAccessKey: "evil-sk",
	})
	require.Error(t, err)
	uAfterRejected, enabled := resolve()
	require.True(t, enabled)
	require.Same(t, u1, uAfterRejected)
	require.Len(t, built, 1)

	// Updating backup S3 credentials must automatically invalidate imageStorage cache
	// without requiring an extra imageStorage.Update or container restart.
	_, err = backup.UpdateS3Config(ctx, BackupS3Config{
		Endpoint:        "https://acct.r2.cloudflarestorage.com",
		Region:          "auto",
		Bucket:          "geili-bucket",
		AccessKeyID:     "fresh-ak",
		SecretAccessKey: "fresh-sk",
		Prefix:          "backups/",
	})
	require.NoError(t, err)

	u2, enabled := resolve()
	require.True(t, enabled)
	require.NotNil(t, u2)
	require.NotSame(t, u1, u2)
	require.Len(t, built, 2)
	require.Equal(t, "fresh-ak", built[1].AccessKeyID)
	require.Equal(t, "fresh-sk", built[1].SecretAccessKey)
}
