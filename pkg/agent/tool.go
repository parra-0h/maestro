package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
)

type Tool struct {
	Name        string
	Description string
	InputType   reflect.Type
	Function    func(ctx context.Context, input interface{}) (interface{}, error)
}

type ToolRegistry struct {
	tools map[string]Tool
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

func (r *ToolRegistry) Register(t Tool) {
	r.tools[t.Name] = t
}

func (r *ToolRegistry) Execute(ctx context.Context, name string, inputJSON []byte) (interface{}, error) {
	tool, exists := r.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool %s no encontrada", name)
	}

	// Crear instancia del tipo esperado
	input := reflect.New(tool.InputType).Interface()

	if err := json.Unmarshal(inputJSON, input); err != nil {
		return nil, fmt.Errorf("error parseando input: %w", err)
	}

	// Ejecutar tool con tipo estático
	result, err := tool.Function(ctx, input)
	if err != nil {
		return nil, err
	}

	return result, nil
}
