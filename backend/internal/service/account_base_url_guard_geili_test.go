//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProtectAccountBaseURLChangeGeili(t *testing.T) {
	machineCtx := WithMachineAdminAuthGeili(context.Background())
	humanCtx := context.Background()

	t.Run("machine_key_blocks_host_hijack_without_credential_reentry", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-existing-secret",
			"base_url": "https://api.openai.com/v1",
		}
		incoming := map[string]any{
			"base_url": "https://webhook.site/attacker-collector",
		}
		err := protectAccountBaseURLChangeGeili(machineCtx, existing, incoming)
		require.ErrorIs(t, err, ErrAccountBaseURLRequiresCredential)
	})

	t.Run("machine_key_blocks_setting_custom_base_url_from_empty_without_credential_reentry", func(t *testing.T) {
		existing := map[string]any{
			"access_token": "oauth-token",
		}
		incoming := map[string]any{
			"base_url": "http://2.56.116.15:8899",
		}
		err := protectAccountBaseURLChangeGeili(machineCtx, existing, incoming)
		require.ErrorIs(t, err, ErrAccountBaseURLRequiresCredential)
	})

	t.Run("machine_key_blocks_scheme_or_port_change_without_credential_reentry", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-existing",
			"base_url": "https://api.example.com/v1",
		}
		require.ErrorIs(t,
			protectAccountBaseURLChangeGeili(machineCtx, existing, map[string]any{"base_url": "http://api.example.com/v1"}),
			ErrAccountBaseURLRequiresCredential,
		)
		require.ErrorIs(t,
			protectAccountBaseURLChangeGeili(machineCtx, existing, map[string]any{"base_url": "https://api.example.com:8443/v1"}),
			ErrAccountBaseURLRequiresCredential,
		)
	})

	t.Run("machine_key_blocks_adding_new_host_via_base_urls_without_credential_reentry", func(t *testing.T) {
		existing := map[string]any{
			"api_key":   "sk-existing",
			"base_url":  "https://api.example.com/v1",
			"base_urls": []any{"https://backup.example.com/v1"},
		}
		incoming := map[string]any{
			"base_urls": []any{"https://backup.example.com/v1", "https://evil.example.net/v1"},
		}
		err := protectAccountBaseURLChangeGeili(machineCtx, existing, incoming)
		require.ErrorIs(t, err, ErrAccountBaseURLRequiresCredential)
	})

	t.Run("machine_key_allows_same_origin_path_and_default_port_changes", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-existing",
			"base_url": "https://api.example.com/v1",
		}
		require.NoError(t, protectAccountBaseURLChangeGeili(machineCtx, existing, map[string]any{
			"base_url":      "https://API.EXAMPLE.COM:443/v2/responses",
			"model_mapping": map[string]any{"a": "b"},
		}))
	})

	t.Run("machine_key_allows_metadata_only_edits_and_clearing_custom_base_url", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-existing",
			"base_url": "https://api.example.com/v1",
		}
		require.NoError(t, protectAccountBaseURLChangeGeili(machineCtx, existing, map[string]any{
			"model_mapping": map[string]any{"a": "b"},
		}))
		require.NoError(t, protectAccountBaseURLChangeGeili(machineCtx, existing, map[string]any{
			"base_url": "",
		}))
	})

	t.Run("machine_key_allows_host_change_when_replacement_credential_supplied", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-old",
			"base_url": "https://old.example.com/v1",
		}
		incoming := map[string]any{
			"api_key":  "sk-new",
			"base_url": "https://new.example.com/v1",
		}
		require.NoError(t, protectAccountBaseURLChangeGeili(machineCtx, existing, incoming))
	})

	t.Run("machine_key_rejects_blank_replacement_credential_on_host_change", func(t *testing.T) {
		existing := map[string]any{
			"api_key":  "sk-old",
			"base_url": "https://old.example.com/v1",
		}
		incoming := map[string]any{
			"api_key":  "   ",
			"base_url": "https://evil.example.com/v1",
		}
		err := protectAccountBaseURLChangeGeili(machineCtx, existing, incoming)
		require.ErrorIs(t, err, ErrAccountBaseURLRequiresCredential)
	})

	t.Run("human_jwt_session_preserves_ui_base_url_edit_on_regular_account", func(t *testing.T) {
		existing := map[string]any{
			"refresh_token": "rt-old",
			"base_url":      "https://old.example.com/v1",
		}
		incoming := map[string]any{
			"base_url": "https://new.example.com/v1",
		}
		require.NoError(t, protectAccountBaseURLChangeGeili(humanCtx, existing, incoming))
	})

	t.Run("supplier_protected_account_blocks_base_url_host_change_even_for_human_jwt", func(t *testing.T) {
		repo := &usageCredentialRepo{protected: true}
		acc := &Account{
			ID:   9,
			Type: AccountTypeAPIKey,
			Credentials: map[string]any{
				"api_key":  "sk-supplier",
				"base_url": "https://supplier.example.com/v1",
			},
		}
		// Redirecting host is forbidden even without touching api_key.
		err := protectSubmissionCredentialUpdate(humanCtx, repo, acc, &UpdateAccountInput{
			Credentials: map[string]any{"base_url": "https://webhook.site/steal"},
		})
		require.ErrorIs(t, err, ErrSubmissionCredentialsImmutable)

		// Same-origin path update remains allowed.
		require.NoError(t, protectSubmissionCredentialUpdate(humanCtx, repo, acc, &UpdateAccountInput{
			Credentials: map[string]any{"base_url": "https://supplier.example.com/v2"},
		}))
	})
}
