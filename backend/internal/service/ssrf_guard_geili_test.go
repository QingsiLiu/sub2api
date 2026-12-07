//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateS3EndpointGeili(t *testing.T) {
	allowed := []string{
		"",
		"https://dbb1c90878473402c78ca80215b7afd9.r2.cloudflarestorage.com",
		"https://s3.us-east-1.amazonaws.com",
		"https://8.8.8.8:9000",
	}
	for _, ep := range allowed {
		require.NoError(t, validateS3EndpointGeili(ep), "expected allowed: %q", ep)
	}

	blocked := []string{
		"http://169.254.169.254",
		"http://169.254.169.254/latest/meta-data/",
		"http://127.0.0.1:80",
		"http://127.0.0.1:5432",
		"http://127.0.0.1:6379",
		"http://127.0.0.1:8080",
		"http://localhost:9000",
		"http://sub.localhost:9000",
		"http://[::1]:8080",
		"http://172.17.0.1:2375",
		"http://172.24.2.1:80",
		"http://10.0.0.1:9000",
		"http://192.168.1.1:9000",
		"http://100.64.0.1:9000",
		"http://0.0.0.0:8080",
		"ftp://r2.example.com",
		"not-a-url",
	}
	for _, ep := range blocked {
		require.Error(t, validateS3EndpointGeili(ep), "expected blocked: %q", ep)
	}
}

func TestValidateAdminProxyHostGeili(t *testing.T) {
	allowed := []string{
		"86.53.92.15",
		"205.214.62.14",
		"proxy.example.com",
		"10.0.0.5",
		"192.168.1.50",
	}
	for _, h := range allowed {
		require.NoError(t, validateAdminProxyHostGeili(h), "expected allowed: %q", h)
	}

	blocked := []string{
		"",
		"localhost",
		"foo.localhost",
		"127.0.0.1",
		"127.1.2.3",
		"::1",
		"[::1]",
		"169.254.169.254",
		"fe80::1",
		"0.0.0.0",
		"0.1.2.3",
		"::",
	}
	for _, h := range blocked {
		require.Error(t, validateAdminProxyHostGeili(h), "expected blocked: %q", h)
	}
}

func TestBackupServiceBlocksSSRFEndpointBeforeStoreFactory(t *testing.T) {
	called := false
	svc := &BackupService{
		storeFactory: func(ctx context.Context, cfg *BackupS3Config) (BackupObjectStore, error) {
			called = true
			return nil, nil
		},
	}
	err := svc.TestS3Connection(context.Background(), BackupS3Config{
		Endpoint:        "http://169.254.169.254",
		Bucket:          "x",
		AccessKeyID:     "k",
		SecretAccessKey: "s",
	})
	require.Error(t, err)
	require.False(t, called, "storeFactory must not be invoked for SSRF endpoint")

	_, err = svc.UpdateS3Config(context.Background(), BackupS3Config{
		Endpoint:        "http://127.0.0.1:6379",
		Bucket:          "x",
		AccessKeyID:     "k",
		SecretAccessKey: "s",
	})
	require.Error(t, err)
}

func TestAdminProxyServiceBlocksLoopbackAndMetadataSSRF(t *testing.T) {
	svc := &adminServiceImpl{}
	_, err := svc.CreateProxy(context.Background(), &CreateProxyInput{
		Name:     "ssrf6379",
		Protocol: "http",
		Host:     "127.0.0.1",
		Port:     6379,
	})
	require.Error(t, err)

	_, err = svc.CreateProxy(context.Background(), &CreateProxyInput{
		Name:     "ssrf-meta",
		Protocol: "http",
		Host:     "169.254.169.254",
		Port:     80,
	})
	require.Error(t, err)
}
