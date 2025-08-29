package agent

import (
	"context"
	"fmt"

	"github.com/insomnius/agent/system"
)

type LLM interface {
	Generate(ctx context.Context, input ...Input) (string, error)
	Thinking(ctx context.Context, input ...Input) (string, error)
}

type LLMOutputType uint

const (
	LLMOutputTypeText LLMOutputType = iota
	LLMOutputTypeTool
	LLMOutputTypeToolCall
	LLMOutputTodoList
)

type LLMOutput struct {
	Type LLMOutputType

	Text     *string
	Tool     *string
	ToolCall *string
	TodoList *[]struct {
		Title   string
		Checked bool
	}
}

type Memory interface {
	Add(ctx context.Context, input Input) error
	Histories(ctx context.Context) ([]string, error)
	Search(ctx context.Context, query string) (string, error)
}

type Input struct {
	Role    Role
	Name    string
	Content any
}

type Tool struct {
	Name        string
	Description string
	Parameters  []struct {
		Name        string
		Type        string
		Description string
	}
}

type Role uint

const (
	RoleAssistant Role = iota
	RoleUser
	RoleToolList
)

type Output struct {
	Content string
}

func NewRunner(llm LLM, memory Memory) *Runner {
	return &Runner{
		llm:    llm,
		memory: memory,
		state:  StateInitial,
	}
}

type State uint8

const (
	StateInitial State = iota
	StateThinking
	StateResponse
	StateStop
)

type Runner struct {
	llm    LLM
	memory Memory
	state  State
}

func (r *Runner) Run(ctx context.Context, input string) (Output, error) {
	inputs := []Input{}

	for {
		switch r.state {
		case StateInitial:
			inputs = append(
				inputs,
				Input{Role: RoleAssistant, Name: "ai-agent", Content: system.DefaultSystemPrompt},
				Input{Role: RoleUser, Name: "user", Content: input},
			)
			r.state = StateThinking
		case StateThinking:
			_, err := r.llm.Thinking(ctx, inputs...)
			if err != nil {
				return Output{}, err
			}

			r.state = StateStop
		case StateResponse:
		case StateStop:
			return Output{}, nil
		default:
			return Output{}, fmt.Errorf("invalid state: %d", r.state)
		}
	}
	// initialThoughtInput := []Input{
	// 	{Role: RoleAssistant, Name: "insomnius-main-agent", Content: system.DefaultSystemPrompt},
	// 	{Role: RoleUser, Name: "user", Content: input},
	// 	{Role: RoleToolList, Name: "insomnius-tool-list", Content: []Tool{
	// 		Tool{
	// 			Name:        "create-todo-list",
	// 			Description: "Create a list of todos",
	// 			Parameters: []struct {
	// 				Name        string
	// 				Type        string
	// 				Description string
	// 			}{
	// 				{Name: "title", Type: "string", Description: "The title of the todo list"},
	// 				{Name: "items", Type: "array", Description: "The list of todos to create"},
	// 			},
	// 		},
	// 		Tool{
	// 			Name:        "explore-web",
	// 			Description: "Explore the web",
	// 			Parameters: []struct {
	// 				Name        string
	// 				Type        string
	// 				Description string
	// 			}{
	// 				{Name: "context", Type: "string", Description: "The context of the web exploration"},
	// 				{Name: "query", Type: "string", Description: "The query to search the web"},
	// 				{Name: "expectations", Type: "string", Description: "The expectations of the web exploration"},
	// 			},
	// 		},
	// 	}},
	// }

	// thought, err := r.llm.Generate(ctx, initialThoughtInput...)
	// if err != nil {
	// 	return Output{}, err
	// }
}
