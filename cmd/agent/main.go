package main

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/parra-0h/maestro/pkg/agent"
	"github.com/parra-0h/maestro/pkg/types"
)

// Modelo simulado con MEMORIA
type DummyModel struct {
	lastResult string
}

func (m *DummyModel) Generate(ctx context.Context, prompt string) (string, error) {
	// Si ya tenemos un resultado, terminamos
	if m.lastResult != "" {
		response := fmt.Sprintf(`{"action": "FINISH", "result": "%s"}`, m.lastResult)
		m.lastResult = "" // reset
		return response, nil
	}

	// Si el prompt contiene el resultado de la búsqueda, guardarlo
	if strings.Contains(prompt, "Resultados para: madrid") {
		m.lastResult = "Encontré vuelos a Madrid por $300 saliendo el 25 de diciembre"
		return `{"action": "FINISH", "result": "Procesando búsqueda..."}`, nil
	}

	// Primera iteración: buscar
	return `{"action": "search", "input": "madrid"}`, nil
}

// Tool de ejemplo
type SearchInput struct {
	Query string `json:"query"`
}

func searchTool(ctx context.Context, input interface{}) (interface{}, error) {
	args := input.(*SearchInput)
	return fmt.Sprintf("Resultados para: %s - Aerolíneas: Iberia, Ryanair, Air Europa", args.Query), nil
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

	fmt.Printf("🎉 Resultado final: %s\n", result)

	// 4. Mostrar memoria
	fmt.Println("\n📝 Memoria del agente:")
	for i, msg := range asistente.Memory.Get() {
		fmt.Printf("[%d] %s: %s\n", i, msg.Role, msg.Content)
	}
}
