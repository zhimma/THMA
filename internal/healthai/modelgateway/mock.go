package modelgateway

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zhimma/grove/internal/datatype"
)

type MockGateway struct{}

func (MockGateway) GenerateText(ctx context.Context, req TextRequest) (TextResponse, error) {
	return mockHealthParseResponse(req.Input, "mock model response")
}

func (MockGateway) AnalyzeVision(ctx context.Context, req VisionRequest) (VisionResponse, error) {
	resp, err := mockHealthParseResponse(req.Input, "mock vision response")
	return VisionResponse(resp), err
}

func (MockGateway) Embed(ctx context.Context, req EmbeddingRequest) (EmbeddingResponse, error) {
	vectors := make([][]float32, 0, len(req.Texts))
	for range req.Texts {
		vectors = append(vectors, []float32{0.1, 0.2, 0.3})
	}
	return EmbeddingResponse{Vectors: vectors}, nil
}

func (MockGateway) Rerank(ctx context.Context, req RerankRequest) (RerankResponse, error) {
	limit := req.TopK
	if limit <= 0 || limit > len(req.Documents) {
		limit = len(req.Documents)
	}
	results := make([]RerankResult, 0, limit)
	for i := 0; i < limit; i++ {
		results = append(results, RerankResult{Index: i, Score: 1 - float64(i)*0.01})
	}
	return RerankResponse{Results: results}, nil
}

var mockUricAcidPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)uric\s*acid[^\d]{0,20}(\d+(?:\.\d+)?)`),
	regexp.MustCompile(`尿酸[^\d]{0,20}(\d+(?:\.\d+)?)`),
}

func mockHealthParseResponse(input datatype.JSONMap, fallbackSummary string) (TextResponse, error) {
	text := strings.TrimSpace(stringFromMap(input, "text_content"))
	if strings.Contains(strings.ToLower(text), "mock_fail") {
		return TextResponse{}, fmt.Errorf("mock parse failure")
	}

	title := stringFromMap(input, "title")
	if title == "" {
		title = "健康材料"
	}
	summary := fallbackSummary
	metrics := []any{}
	value := mockExtractUricAcidValue(text)
	if value > 0 {
		high := 420.0
		metrics = []any{
			map[string]any{
				"code":           "uric_acid",
				"name":           "尿酸",
				"value":          value,
				"unit":           "umol/L",
				"reference_high": high,
			},
		}
		if value > high {
			summary = fmt.Sprintf("尿酸 %.0f umol/L，高于参考上限 %.0f umol/L。", value, high)
		} else {
			summary = fmt.Sprintf("尿酸 %.0f umol/L。", value)
		}
	}

	payload := datatype.JSONMap{
		"summary":  summary,
		"metrics":  metrics,
		"concerns": []any{},
		"archive_drafts": []any{
			map[string]any{
				"title":       title,
				"category":    "lab_report",
				"summary":     summary,
				"occurred_at": time.Now().Format(time.RFC3339),
				"metrics":     metrics,
			},
		},
	}
	raw, _ := json.Marshal(payload)
	return TextResponse{
		Text: string(raw),
		JSON: payload,
	}, nil
}

func mockExtractUricAcidValue(text string) float64 {
	for _, pattern := range mockUricAcidPatterns {
		matches := pattern.FindStringSubmatch(text)
		if len(matches) < 2 {
			continue
		}
		value, err := strconv.ParseFloat(matches[1], 64)
		if err == nil {
			return value
		}
	}
	return 0
}

func stringFromMap(values datatype.JSONMap, key string) string {
	if values == nil {
		return ""
	}
	value, ok := values[key]
	if !ok {
		return ""
	}
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}
