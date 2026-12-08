package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestExtractGeminiReasoningEffortFromBody(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "minimal", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"MINIMAL"}}}`, want: "minimal"},
		{name: "low", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"low"}}}`, want: "low"},
		{name: "medium", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"Medium"}}}`, want: "medium"},
		{name: "high", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"HIGH"}}}`, want: "high"},
		{name: "xhigh upper", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"XHIGH"}}}`, want: "xhigh"},
		{name: "xhigh mixed with spaces", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"  XHigh "}}}`, want: "xhigh"},
		{name: "snake case xhigh", body: `{"generation_config":{"thinking_config":{"thinking_level":"xhigh"}}}`, want: "xhigh"},
		{name: "budget only omitted", body: `{"generationConfig":{"thinkingConfig":{"thinkingBudget":8192}}}`, want: ""},
		{name: "unknown level omitted", body: `{"generationConfig":{"thinkingConfig":{"thinkingLevel":"turbo"}}}`, want: ""},
		{name: "empty body", body: `{}`, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractGeminiReasoningEffortFromBody([]byte(tt.body))
			if tt.want == "" {
				require.Nil(t, got)
				return
			}
			require.NotNil(t, got)
			require.Equal(t, tt.want, *got)
		})
	}
}

func TestGeminiForwardNative_PreservesAndRecordsXHighThinkingLevel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	upstreamBody := `data: {"candidates":[{"content":{"role":"model","parts":[{"text":"ok"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":10,"candidatesTokenCount":5,"thoughtsTokenCount":20}}` + "\n\n"
	upstream := &queuedHTTPUpstreamStub{responses: []*http.Response{{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
		Body:       io.NopCloser(strings.NewReader(upstreamBody)),
	}}}
	svc := &GeminiMessagesCompatService{httpUpstream: upstream, cfg: &config.Config{}}
	body := []byte(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"generationConfig":{"thinkingConfig":{"thinkingLevel":"XHIGH","includeThoughts":true}}}`)
	c, rec := newAntigravityCompatContext(http.MethodPost, "/v1beta/models/gemini-4-neon:streamGenerateContent?alt=sse", body)

	result, err := svc.ForwardNative(context.Background(), c, geminiCompatThinkingTestAccount(), "gemini-4-neon", "streamGenerateContent", true, body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Len(t, upstream.requestBodies, 1)
	require.Equal(t, "XHIGH", gjson.GetBytes(upstream.requestBodies[0], "generationConfig.thinkingConfig.thinkingLevel").String())
	require.Equal(t, "xhigh", optionalStringValue(result.ReasoningEffort))
}

func TestGeminiNeonAndHydrogenPricingAliases(t *testing.T) {
	neonBase := &LiteLLMModelPricing{InputCostPerToken: 3e-6, OutputCostPerToken: 15e-6, CacheReadInputTokenCost: 0.15e-6}
	hydrogenBase := &LiteLLMModelPricing{InputCostPerToken: 1.5e-6, OutputCostPerToken: 7.5e-6, CacheReadInputTokenCost: 0.075e-6}
	svc := &PricingService{pricingData: map[string]*LiteLLMModelPricing{
		"gemini-4-neon":     neonBase,
		"gemini-4-hydrogen": hydrogenBase,
	}}
	for _, model := range []string{
		"gemini-4-neon", "gemini-4-neon-low", "gemini-4-neon-medium", "gemini-4-neon-high", "gemini-4-neon-xhigh", "gemini-4-neon-tiered",
		"models/gemini-4-neon-xhigh", "projects/p/locations/global/publishers/google/models/gemini-4-neon-xhigh",
	} {
		t.Run(model, func(t *testing.T) {
			require.Same(t, neonBase, svc.GetIdentifiedModelPricing(model))
		})
	}
	for _, model := range []string{
		"gemini-4-hydrogen", "gemini-4-hydrogen-low", "gemini-4-hydrogen-medium", "gemini-4-hydrogen-high", "gemini-4-hydrogen-xhigh", "gemini-4-hydrogen-tiered",
		"models/gemini-4-hydrogen-xhigh",
	} {
		t.Run(model, func(t *testing.T) {
			require.Same(t, hydrogenBase, svc.GetIdentifiedModelPricing(model))
		})
	}
	// A separately published tier price must take precedence over base normalization.
	tier := &LiteLLMModelPricing{InputCostPerToken: 3.5e-6}
	svc.pricingData["gemini-4-neon-xhigh"] = tier
	require.Same(t, tier, svc.GetIdentifiedModelPricing("gemini-4-neon-xhigh"))
	require.Equal(t, "gemini-4-neon-cyber", normalizeGeminiThinkingTierAlias("gemini-4-neon-cyber"))
}

func TestGeminiNeonFallbackBilling(t *testing.T) {
	svc := NewBillingService(&config.Config{}, nil)
	tokens := UsageTokens{InputTokens: 1_000_000, OutputTokens: 1_000_000, CacheReadTokens: 1_000_000}
	for _, model := range []string{
		"gemini-4-neon", "gemini-4-neon-low", "gemini-4-neon-medium", "gemini-4-neon-high", "gemini-4-neon-xhigh",
		"models/gemini-4-neon", "projects/p/locations/global/publishers/google/models/gemini-4-neon-xhigh",
	} {
		t.Run(model, func(t *testing.T) {
			cost, err := svc.CalculateCost(model, tokens, 1)
			require.NoError(t, err)
			require.InDelta(t, 3, cost.InputCost, 1e-12)
			require.InDelta(t, 15, cost.OutputCost, 1e-12)
			require.InDelta(t, 0.15, cost.CacheReadCost, 1e-12)
			require.InDelta(t, 18.15, cost.TotalCost, 1e-12)
			priority, err := svc.CalculateCostWithServiceTier(model, tokens, 1, "priority")
			require.NoError(t, err)
			require.InDelta(t, 18.15*1.8, priority.TotalCost, 1e-12)
			require.Zero(t, svc.CacheStoragePricePerTokenHour(model))
		})
	}
}
