package inference

import (
	"context"
	"fmt"
)

// GGUFModel carga y ejecuta modelos GGUF
type GGUFModel struct {
	Path string
}

func NewGGUFModel(path string) *GGUFModel {
	return &GGUFModel{
		Path: path,
	}
}

func (m *GGUFModel) Generate(ctx context.Context, prompt string) (string, error) {
	// Aquí irá la integración con llama.cpp, whisper.cpp, etc.
	// Por ahora, simulamos respuestas
	return fmt.Sprintf(`{"action": "FINISH", "result": "Procesado: %s"}`, prompt), nil
}
