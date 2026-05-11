package governance

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhimma/grove/internal/datatype"
	"github.com/zhimma/grove/internal/healthai/registry"
)

type SchemaValidator struct {
	registry registry.SchemaRegistry
}

func NewSchemaValidator(registry registry.SchemaRegistry) *SchemaValidator {
	return &SchemaValidator{registry: registry}
}

func (v *SchemaValidator) Validate(ctx context.Context, schemaCode, schemaVersion string, output datatype.JSONMap) error {
	if v == nil || v.registry == nil {
		return nil
	}
	contract, err := v.registry.GetSchema(ctx, schemaCode, schemaVersion)
	if err != nil {
		return err
	}
	return ValidateJSONMap(contract.Schema, output)
}

func ValidateJSONMap(schema datatype.JSONMap, output datatype.JSONMap) error {
	if schema == nil {
		return nil
	}
	if strings.EqualFold(stringFromMap(schema, "type"), "object") && output == nil {
		return fmt.Errorf("governance: output must be object")
	}

	for _, key := range stringSliceFromAny(schema["required"]) {
		if _, ok := output[key]; !ok {
			return fmt.Errorf("governance: missing required output field %s", key)
		}
	}

	properties, _ := schema["properties"].(map[string]any)
	for key, rawProperty := range properties {
		value, exists := output[key]
		if !exists || value == nil {
			continue
		}
		property, _ := rawProperty.(map[string]any)
		if err := validateType(key, stringFromMap(datatype.JSONMap(property), "type"), value); err != nil {
			return err
		}
	}
	return nil
}

func validateType(key, expected string, value any) error {
	switch strings.ToLower(strings.TrimSpace(expected)) {
	case "", "any":
		return nil
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("governance: output field %s must be string", key)
		}
	case "array":
		switch value.(type) {
		case []any, []string, []map[string]any:
			return nil
		default:
			return fmt.Errorf("governance: output field %s must be array", key)
		}
	case "object":
		switch value.(type) {
		case map[string]any, datatype.JSONMap:
			return nil
		default:
			return fmt.Errorf("governance: output field %s must be object", key)
		}
	case "number":
		switch value.(type) {
		case int, int64, float32, float64:
			return nil
		default:
			return fmt.Errorf("governance: output field %s must be number", key)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("governance: output field %s must be boolean", key)
		}
	}
	return nil
}

func stringSliceFromAny(value any) []string {
	switch items := value.(type) {
	case []string:
		return items
	case []any:
		out := make([]string, 0, len(items))
		for _, item := range items {
			text, _ := item.(string)
			if strings.TrimSpace(text) != "" {
				out = append(out, strings.TrimSpace(text))
			}
		}
		return out
	default:
		return nil
	}
}

func stringFromMap(values datatype.JSONMap, key string) string {
	if values == nil {
		return ""
	}
	text, _ := values[key].(string)
	return strings.TrimSpace(text)
}
