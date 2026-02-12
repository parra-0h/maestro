package main

import (
	"context"
	"fmt"
	"log"
	"reflect"

	"github.com/maestro-org/maestro/pkg/agent"
	"github.com/maestro-org/maestro/pkg/types"
)

// Modelo simulado (tú lo reemplazarás con GGUF real)
type DummyModel struct{}

func (m *DummyModel) Generate(ctx context.Context, prompt string) (string, error) {
	return `{"action": "search", "input": "madrid"}`, nil
}

// Tool de ejemplo
type SearchInput struct {
	Query string `json:"query"`
}

func searchTool(ctx context.Context, input interface{}) (interface{}, error) {
	args := input.(*SearchInput)
	return fmt.Sprintf("Resultados para: %s", args.Query), nil
}

func main() {
	// 1. Registrar tools
	registry := agent.NewToolRegistry()
	registry.Register(agent.Tool{
		Name:        "search",
		Description: "Busca información en internet",
		InputType:   reflect.TypeOf(SearchInput{}),
		Function:    searchTool,
	})

	// 2. Configurar agente
	config := types.AgentConfig{
		Name:        "asistente",
		Model:       &DummyModel{},
		MaxTokens:   1000,
		Temperature: 0.7,
	}

	asistente := agent.NewAgent(config, registry, agent.WithMaxIterations(5))

	// 3. Ejecutar tarea
	task := agent.Task{
		Input: "Necesito vuelos a Madrid",
		Tools: []string{"search"},
	}

	result, err := asistente.Execute(context.Background(), task)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Resultado final: %s\n", result)

	// 4. Mostrar memoria
	fmt.Println("\nMemoria del agente:")
	for i, msg := range asistente.Memory.Get() {
		fmt.Printf("[%d] %s: %s\n", i, msg.Role, msg.Content)
	}
}
