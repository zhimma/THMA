package modelgateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/zhimma/grove/internal/config"
	"github.com/zhimma/grove/internal/datatype"
)

var ErrUnsupported = errors.New("modelgateway: unsupported")

type OpenAICompatibleGateway struct {
	baseURL        string
	apiKey         string
	textModel      string
	visionModel    string
	embeddingModel string
	rerankModel    string
	client         *http.Client
}

func NewFromConfig(cfg config.ModelGatewayConfig) (Gateway, error) {
	provider := normalizeProvider(cfg.Provider)
	switch provider {
	case "mock":
		return MockGateway{}, nil
	case "openai-compatible":
		return NewOpenAICompatible(cfg)
	default:
		return nil, fmt.Errorf("modelgateway: unsupported provider %q", cfg.Provider)
	}
}

func NewOpenAICompatible(cfg config.ModelGatewayConfig) (*OpenAICompatibleGateway, error) {
	if err := validateOpenAICompatibleConfig(cfg); err != nil {
		return nil, err
	}

	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}

	return &OpenAICompatibleGateway{
		baseURL:        strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		apiKey:         strings.TrimSpace(cfg.APIKey),
		textModel:      strings.TrimSpace(cfg.TextModel),
		visionModel:    strings.TrimSpace(cfg.VisionModel),
		embeddingModel: strings.TrimSpace(cfg.EmbeddingModel),
		rerankModel:    strings.TrimSpace(cfg.RerankModel),
		client: &http.Client{
			Timeout: timeout,
		},
	}, nil
}

func (g *OpenAICompatibleGateway) GenerateText(ctx context.Context, req TextRequest) (TextResponse, error) {
	messageText := buildUserText(req.TraceID, req.TaskType, req.PromptVersion, req.Input)
	if messageText == "" {
		messageText = "Return the requested result."
	}

	payload := map[string]any{
		"model": g.resolveModel(req.Model, g.textModel),
		"messages": []map[string]any{
			{
				"role":    "system",
				"content": defaultPrompt(req.Prompt),
			},
			{
				"role":    "user",
				"content": messageText,
			},
		},
	}

	raw, usage, err := g.requestChatCompletion(ctx, payload)
	if err != nil {
		return TextResponse{}, err
	}

	return TextResponse{
		Text:       raw,
		JSON:       parseStructuredOutput(raw),
		TokenUsage: usage,
	}, nil
}

func (g *OpenAICompatibleGateway) AnalyzeVision(ctx context.Context, req VisionRequest) (VisionResponse, error) {
	textBlock := buildUserText(req.TraceID, req.TaskType, req.PromptVersion, req.Input)
	if textBlock == "" {
		textBlock = "Analyze the provided image."
	}

	payload := map[string]any{
		"model": g.resolveModel(req.Model, g.visionModel),
		"messages": []map[string]any{
			{
				"role":    "system",
				"content": defaultPrompt(req.Prompt),
			},
			{
				"role": "user",
				"content": []map[string]any{
					{
						"type": "text",
						"text": textBlock,
					},
					{
						"type": "image_url",
						"image_url": map[string]any{
							"url": req.FileURL,
						},
					},
				},
			},
		},
	}

	raw, usage, err := g.requestChatCompletion(ctx, payload)
	if err != nil {
		return VisionResponse{}, err
	}

	return VisionResponse{
		Text:       raw,
		JSON:       parseStructuredOutput(raw),
		TokenUsage: usage,
	}, nil
}

func (g *OpenAICompatibleGateway) Embed(ctx context.Context, req EmbeddingRequest) (EmbeddingResponse, error) {
	payload := map[string]any{
		"model": g.resolveModel(req.Model, g.embeddingModel),
		"input": req.Texts,
	}

	var resp struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := g.doJSON(ctx, http.MethodPost, "/embeddings", payload, &resp); err != nil {
		return EmbeddingResponse{}, err
	}

	sort.Slice(resp.Data, func(i, j int) bool {
		return resp.Data[i].Index < resp.Data[j].Index
	})
	vectors := make([][]float32, 0, len(resp.Data))
	for _, item := range resp.Data {
		vectors = append(vectors, item.Embedding)
	}
	return EmbeddingResponse{Vectors: vectors}, nil
}

func (g *OpenAICompatibleGateway) Rerank(ctx context.Context, req RerankRequest) (RerankResponse, error) {
	model := g.resolveModel(req.Model, g.rerankModel)
	if strings.TrimSpace(model) == "" {
		return RerankResponse{}, fmt.Errorf("%w: rerank model is not configured", ErrUnsupported)
	}

	payload := map[string]any{
		"model":     model,
		"query":     req.Query,
		"documents": req.Documents,
	}
	if req.TopK > 0 {
		payload["top_n"] = req.TopK
	}

	type rerankItem struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
		Score          float64 `json:"score"`
	}
	var resp struct {
		Results []rerankItem `json:"results"`
		Data    []rerankItem `json:"data"`
	}
	if err := g.doJSON(ctx, http.MethodPost, "/rerank", payload, &resp); err != nil {
		var statusErr *httpStatusError
		if errors.As(err, &statusErr) && isUnsupportedStatus(statusErr.StatusCode) {
			return RerankResponse{}, fmt.Errorf("%w: rerank endpoint unavailable (status %d)", ErrUnsupported, statusErr.StatusCode)
		}
		return RerankResponse{}, err
	}

	items := resp.Results
	if len(items) == 0 {
		items = resp.Data
	}
	results := make([]RerankResult, 0, len(items))
	for _, item := range items {
		score := item.RelevanceScore
		if score == 0 {
			score = item.Score
		}
		results = append(results, RerankResult{
			Index: item.Index,
			Score: score,
		})
	}
	return RerankResponse{Results: results}, nil
}

type httpStatusError struct {
	Method     string
	Path       string
	StatusCode int
	Message    string
}

func (e *httpStatusError) Error() string {
	if strings.TrimSpace(e.Message) == "" {
		return fmt.Sprintf("modelgateway: %s %s returned status %d", e.Method, e.Path, e.StatusCode)
	}
	return fmt.Sprintf("modelgateway: %s %s returned status %d: %s", e.Method, e.Path, e.StatusCode, e.Message)
}

func (g *OpenAICompatibleGateway) requestChatCompletion(ctx context.Context, payload map[string]any) (string, TokenUsage, error) {
	var resp struct {
		Choices []struct {
			Message struct {
				Content any `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage TokenUsage `json:"usage"`
	}
	if err := g.doJSON(ctx, http.MethodPost, "/chat/completions", payload, &resp); err != nil {
		return "", TokenUsage{}, err
	}
	if len(resp.Choices) == 0 {
		return "", TokenUsage{}, fmt.Errorf("modelgateway: chat completion returned no choices")
	}
	text, err := stringifyContent(resp.Choices[0].Message.Content)
	if err != nil {
		return "", TokenUsage{}, err
	}
	return text, resp.Usage, nil
}

func (g *OpenAICompatibleGateway) doJSON(ctx context.Context, method, path string, payload any, target any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("modelgateway: marshal %s %s request: %w", method, path, err)
	}

	req, err := http.NewRequestWithContext(ctx, method, g.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("modelgateway: build %s %s request: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+g.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("modelgateway: %s %s request failed: %w", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("modelgateway: read %s %s response: %w", method, path, err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &httpStatusError{
			Method:     method,
			Path:       path,
			StatusCode: resp.StatusCode,
			Message:    extractErrorMessage(raw),
		}
	}
	if err := json.Unmarshal(raw, target); err != nil {
		return fmt.Errorf("modelgateway: decode %s %s response: %w", method, path, err)
	}
	return nil
}

func validateOpenAICompatibleConfig(cfg config.ModelGatewayConfig) error {
	missing := make([]string, 0, 5)
	if strings.TrimSpace(cfg.BaseURL) == "" {
		missing = append(missing, "base_url")
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		missing = append(missing, "api_key")
	}
	if strings.TrimSpace(cfg.TextModel) == "" {
		missing = append(missing, "text_model")
	}
	if strings.TrimSpace(cfg.VisionModel) == "" {
		missing = append(missing, "vision_model")
	}
	if strings.TrimSpace(cfg.EmbeddingModel) == "" {
		missing = append(missing, "embedding_model")
	}
	if len(missing) > 0 {
		return fmt.Errorf("modelgateway: missing config fields: %s", strings.Join(missing, ", "))
	}
	return nil
}

func normalizeProvider(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "mock":
		return "mock"
	case "openai", "openai-compatible", "openai_compatible":
		return "openai-compatible"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func defaultPrompt(prompt string) string {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return "You are a structured health AI assistant."
	}
	return prompt
}

func buildUserText(traceID, taskType, promptVersion string, input datatype.JSONMap) string {
	parts := make([]string, 0, 4)
	if strings.TrimSpace(traceID) != "" {
		parts = append(parts, "trace_id: "+strings.TrimSpace(traceID))
	}
	if strings.TrimSpace(taskType) != "" {
		parts = append(parts, "task_type: "+strings.TrimSpace(taskType))
	}
	if strings.TrimSpace(promptVersion) != "" {
		parts = append(parts, "prompt_version: "+strings.TrimSpace(promptVersion))
	}
	if len(input) > 0 {
		raw, err := json.Marshal(input)
		if err == nil {
			parts = append(parts, "input_json: "+string(raw))
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func parseStructuredOutput(text string) datatype.JSONMap {
	text = strings.TrimSpace(text)
	if text == "" {
		return datatype.JSONMap{}
	}

	var object map[string]any
	if err := json.Unmarshal([]byte(text), &object); err == nil {
		return datatype.JSONMap(object)
	}
	return datatype.JSONMap{"text": text}
}

func stringifyContent(content any) (string, error) {
	switch value := content.(type) {
	case string:
		return strings.TrimSpace(value), nil
	case []any:
		var builder strings.Builder
		for _, item := range value {
			part, ok := item.(map[string]any)
			if !ok {
				continue
			}
			text, _ := part["text"].(string)
			if strings.TrimSpace(text) == "" {
				continue
			}
			if builder.Len() > 0 {
				builder.WriteString("\n")
			}
			builder.WriteString(strings.TrimSpace(text))
		}
		if builder.Len() == 0 {
			return "", fmt.Errorf("modelgateway: unsupported chat completion content format")
		}
		return builder.String(), nil
	default:
		return "", fmt.Errorf("modelgateway: unsupported chat completion content type %T", content)
	}
}

func extractErrorMessage(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return ""
	}

	var payload struct {
		Error   any    `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(raw, &payload); err == nil {
		switch value := payload.Error.(type) {
		case string:
			if strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		case map[string]any:
			if message, ok := value["message"].(string); ok && strings.TrimSpace(message) != "" {
				return strings.TrimSpace(message)
			}
		}
		if strings.TrimSpace(payload.Message) != "" {
			return strings.TrimSpace(payload.Message)
		}
	}
	return trimmed
}

func isUnsupportedStatus(code int) bool {
	switch code {
	case http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return true
	default:
		return false
	}
}

func (g *OpenAICompatibleGateway) resolveModel(override, fallback string) string {
	if strings.TrimSpace(override) != "" {
		return strings.TrimSpace(override)
	}
	return strings.TrimSpace(fallback)
}
