package registry

import (
	"context"

	"github.com/zhimma/grove/internal/datatype"
)

type PromptTemplate struct {
	Code    string
	Version string
	Locale  string
	Content string
	Inputs  datatype.JSONMap
}

type SchemaContract struct {
	Code    string
	Version string
	Schema  datatype.JSONMap
}

type PromptRegistry interface {
	GetPrompt(ctx context.Context, code, version string) (PromptTemplate, error)
}

type SchemaRegistry interface {
	GetSchema(ctx context.Context, code, version string) (SchemaContract, error)
}
