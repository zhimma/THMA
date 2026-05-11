package modelgateway

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zhimma/grove/internal/config"
	"github.com/zhimma/grove/internal/datatype"
)

func TestMockGatewayReturnsDeterministicResponses(t *testing.T) {
	t.Parallel()

	gateway := MockGateway{}

	textResp, err := gateway.GenerateText(context.Background(), TextRequest{})
	require.NoError(t, err)
	require.Equal(t, "mock model response", textResp.JSON["summary"])
	require.NotEmpty(t, textResp.Text)

	visionResp, err := gateway.AnalyzeVision(context.Background(), VisionRequest{})
	require.NoError(t, err)
	require.Equal(t, "mock vision response", visionResp.JSON["summary"])
	require.NotEmpty(t, visionResp.Text)

	embedResp, err := gateway.Embed(context.Background(), EmbeddingRequest{Texts: []string{"a", "b"}})
	require.NoError(t, err)
	require.Len(t, embedResp.Vectors, 2)
	require.Equal(t, []float32{0.1, 0.2, 0.3}, embedResp.Vectors[0])

	rerankResp, err := gateway.Rerank(context.Background(), RerankRequest{
		Documents: []string{"a", "b", "c"},
		TopK:      2,
	})
	require.NoError(t, err)
	require.Equal(t, []RerankResult{
		{Index: 0, Score: 1},
		{Index: 1, Score: 0.99},
	}, rerankResp.Results)
}

func TestNewFromConfigRejectsMissingRequiredFields(t *testing.T) {
	t.Parallel()

	_, err := NewFromConfig(config.ModelGatewayConfig{
		Provider:       "openai-compatible",
		APIKey:         "secret",
		TextModel:      "gpt-4.1-mini",
		VisionModel:    "gpt-4.1-mini",
		EmbeddingModel: "text-embedding-3-small",
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "base_url")
}

func TestGenerateTextReturnsHTTPFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/chat/completions", r.URL.Path)
		require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		http.Error(w, `{"error":{"message":"upstream failed"}}`, http.StatusBadGateway)
	}))
	defer server.Close()

	gateway := newTestGateway(t, server.URL)

	_, err := gateway.GenerateText(context.Background(), TextRequest{
		Prompt: "Summarize the report",
		Input:  datatype.JSONMap{"text": "blood pressure normal"},
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "502")
	require.ErrorContains(t, err, "upstream failed")
}

func TestGenerateTextReturnsDecodeErrorOnInvalidJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[`))
	}))
	defer server.Close()

	gateway := newTestGateway(t, server.URL)

	_, err := gateway.GenerateText(context.Background(), TextRequest{
		Prompt: "Summarize the report",
	})
	require.Error(t, err)
	require.ErrorContains(t, err, "decode")
}

func TestAnalyzeVisionParsesChatCompletionResponse(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/chat/completions", r.URL.Path)

		var payload map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Equal(t, "gpt-4.1-vision", payload["model"])

		messages := payload["messages"].([]any)
		userMessage := messages[len(messages)-1].(map[string]any)
		content := userMessage["content"].([]any)
		imageBlock := content[len(content)-1].(map[string]any)
		require.Equal(t, "image_url", imageBlock["type"])

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices":[{"message":{"content":"{\"summary\":\"vision ok\"}"}}],
			"usage":{"prompt_tokens":11,"completion_tokens":7,"total_tokens":18}
		}`))
	}))
	defer server.Close()

	gateway := newTestGateway(t, server.URL)

	resp, err := gateway.AnalyzeVision(context.Background(), VisionRequest{
		Prompt:  "Describe the image",
		FileURL: "https://example.com/report.png",
	})
	require.NoError(t, err)
	require.Equal(t, `{"summary":"vision ok"}`, resp.Text)
	require.Equal(t, datatype.JSONMap{"summary": "vision ok"}, resp.JSON)
	require.Equal(t, TokenUsage{PromptTokens: 11, CompletionTokens: 7, TotalTokens: 18}, resp.TokenUsage)
}

func TestEmbedParsesEmbeddingVectors(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/embeddings", r.URL.Path)

		var payload map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		require.Equal(t, "text-embedding-3-small", payload["model"])

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data":[
				{"index":1,"embedding":[0.3,0.4]},
				{"index":0,"embedding":[0.1,0.2]}
			]
		}`))
	}))
	defer server.Close()

	gateway := newTestGateway(t, server.URL)

	resp, err := gateway.Embed(context.Background(), EmbeddingRequest{
		Texts: []string{"first", "second"},
	})
	require.NoError(t, err)
	require.Equal(t, [][]float32{
		{0.1, 0.2},
		{0.3, 0.4},
	}, resp.Vectors)
}

func TestRerankReturnsUnsupportedWhenEndpointMissing(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/rerank", r.URL.Path)
		http.NotFound(w, r)
	}))
	defer server.Close()

	gateway := newTestGateway(t, server.URL)

	_, err := gateway.Rerank(context.Background(), RerankRequest{
		Query:     "bp",
		Documents: []string{"blood pressure", "blood sugar"},
	})
	require.ErrorIs(t, err, ErrUnsupported)
	require.ErrorContains(t, err, "rerank")
}

func newTestGateway(t *testing.T, baseURL string) Gateway {
	t.Helper()

	gateway, err := NewFromConfig(config.ModelGatewayConfig{
		Provider:       "openai-compatible",
		BaseURL:        strings.TrimRight(baseURL, "/"),
		APIKey:         "secret",
		TextModel:      "gpt-4.1-mini",
		VisionModel:    "gpt-4.1-vision",
		EmbeddingModel: "text-embedding-3-small",
		RerankModel:    "jina-reranker-v2-base-multilingual",
		TimeoutSeconds: 5,
	})
	require.NoError(t, err)
	return gateway
}
