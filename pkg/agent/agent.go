package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/maestro-org/maestro/pkg/types"
)

type Agent struct {
	ID            string
	Name          string
	Model         types.Model
	Registry      *ToolRegistry
	Memory        *Memory
	Config        types.AgentConfig
	MaxIterations int
}

type AgentOption func(*Agent)

func WithMaxIterations(n int) AgentOption {
	return func(a *Agent) { a.MaxIterations = n }
}

func NewAgent(config types.AgentConfig, registry *ToolRegistry, opts ...AgentOption) *Agent {
	agent := &Agent{
		ID:            uuid.New().String(),
		Name:          config.Name,
		Model:         config.Model,
		Registry:      registry,
		Memory:        NewMemory(),
		Config:        config,
		MaxIterations: 10, // default
	}

	for _, opt := range opts {
		opt(agent)
	}

	return agent
}

type Task struct {
	Input  string
	Tools  []string
	Output string
}

func (a *Agent) Execute(ctx context.Context, task Task) (string, error) {
	a.Memory.Add(types.Message{
		Role:    "user",
		Content: task.Input,
	})

	for i := 0; i < a.MaxIterations; i++ {
		// 1. Plan: ¿qué tool necesitamos?
		plan, err := a.plan(ctx, task.Input, task.Tools)
		if err != nil {
			return "", err
		}

		// 2. Si no hay más acciones, terminamos
		if plan.Action == "FINISH" {
			return plan.Result, nil
		}

		// 3. Ejecutar tool
		result, err := a.Registry.Execute(ctx, plan.Action, []byte(plan.Input))
		if err != nil {
			a.Memory.Add(types.Message{
				Role:    "system",
				Content: fmt.Sprintf("Error ejecutando %s: %v", plan.Action, err),
			})
			continue
		}

		// 4. Guardar resultado
		resultJSON, _ := json.Marshal(result)
		a.Memory.Add(types.Message{
			Role:    "tool",
			Content: fmt.Sprintf("%s: %s", plan.Action, string(resultJSON)),
		})

		task.Input = string(resultJSON)
	}

	return "", fmt.Errorf("agente excedió el máximo de iteraciones (%d)", a.MaxIterations)
}

type Plan struct {
	Action string `json:"action"`
	Input  string `json:"input"`
	Result string `json:"result,omitempty"`
}

func (a *Agent) plan(ctx context.Context, input string, availableTools []string) (*Plan, error) {
	// Construir prompt para el modelo
	toolsDesc := a.buildToolsDescription(availableTools)

	prompt := fmt.Sprintf(`Tienes acceso a estas herramientas:
%s

Basado en el historial y el input del usuario, decide qué herramienta usar.
Responde SOLO con JSON: {"action": "nombre_tool", "input": "argumento"}

Input: %s`, toolsDesc, input)

	response, err := a.Model.Generate(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var plan Plan
	if err := json.Unmarshal([]byte(response), &plan); err != nil {
		// Si falla el parseo, terminamos
		return &Plan{Action: "FINISH", Result: response}, nil
	}

	return &plan, nil
}

func (a *Agent) buildToolsDescription(toolNames []string) string {
	var desc strings.Builder
	for _, name := range toolNames {
		if tool, exists := a.Registry.tools[name]; exists {
			desc.WriteString(fmt.Sprintf("- %s: %s\n", name, tool.Description))
		}
	}
	return desc.String()
}
