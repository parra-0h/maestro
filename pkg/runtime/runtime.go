package runtime

import (
	"context"
	
	"github.com/parra-0h/maestro/pkg/agent"
	"github.com/parra-0h/maestro/pkg/inference"
	"github.com/parra-0h/maestro/pkg/types"
)

type Runtime struct {
	Model   *inference.GGUFModel
	Agent   *agent.Agent
	Tools   *agent.ToolRegistry
}

func New(modelPath string) *Runtime {
	model := inference.NewGGUFModel(modelPath)
	tools := agent.NewToolRegistry()
	
	config := types.AgentConfig{
		Name:        "maestro",
		Model:       model,
		MaxTokens:   2048,
		Temperature: 0.7,
	}
	
	agente := agent.NewAgent(config, tools, agent.WithMaxIterations(10))
	
	return &Runtime{
		Model: model,
		Agent: agente,
		Tools: tools,
	}
}

func (r *Runtime) Run(ctx context.Context, input string) (string, error) {
	task := agent.Task{
		Input: input,
		Tools: []string{}, // Se llenará dinámicamente
	}
	return r.Agent.Execute(ctx, task)
}
