package llm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/insomnius/agent"
	"github.com/openai/openai-go/v2"
	"github.com/openai/openai-go/v2/option"
	"github.com/openai/openai-go/v2/packages/param"
	"github.com/openai/openai-go/v2/shared"
)

type DeepSeek struct {
	client openai.Client
}

func NewDeepSeek(apiKey string) *DeepSeek {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com/v1"),
	)

	return &DeepSeek{
		client: client,
	}
}

func (d *DeepSeek) Generate(ctx context.Context, input ...agent.Input) (string, error) {
	completionParams := openai.ChatCompletionNewParams{
		Model: "deepseek-chat",
	}

	var tools []openai.ChatCompletionToolUnionParam

	for _, input := range input {
		switch input.Role {
		case agent.RoleAssistant:
			completionParams.Messages = append(completionParams.Messages, openai.ChatCompletionMessageParamUnion{
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: param.Opt[string]{Value: input.Content.(string)},
					},
					Name: param.Opt[string]{Value: input.Name},
				},
			})
		case agent.RoleUser:
			completionParams.Messages = append(completionParams.Messages, openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Role: "user",
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: param.Opt[string]{Value: input.Content.(string)},
					},
					Name: param.Opt[string]{Value: input.Name},
				},
			})
		case agent.RoleToolList:
			for _, tool := range input.Content.([]agent.Tool) {
				openaiTool := d.convertToOpenAITool(tool)
				tools = append(tools, openaiTool)
			}
		}
	}

	// Add tools to completion parameters if any tools were provided
	if len(tools) > 0 {
		completionParams.Tools = tools
		completionParams.ToolChoice = openai.ChatCompletionToolChoiceOptionUnionParam{
			OfAuto: param.Opt[string]{Value: "auto"},
		}
	}

	res, err := d.client.Chat.Completions.New(ctx, completionParams, d.client.Options...)
	if err != nil {
		return "", err
	}

	json, _ := json.Marshal(res)
	fmt.Println("[INSOMNIUS][deepseek][GENERATE]: ", string(json))

	return res.Choices[0].Message.Content, nil
}

func (d *DeepSeek) Thinking(ctx context.Context, input ...agent.Input) (string, error) {
	completionParams := openai.ChatCompletionNewParams{
		Model:          "deepseek-chat",
		ResponseFormat: openai.ChatCompletionNewParamsResponseFormatUnion{},
	}

	for _, input := range input {
		switch input.Role {
		case agent.RoleAssistant:
			completionParams.Messages = append(completionParams.Messages, openai.ChatCompletionMessageParamUnion{
				OfAssistant: &openai.ChatCompletionAssistantMessageParam{
					Content: openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: param.Opt[string]{Value: input.Content.(string)},
					},
					Name: param.Opt[string]{Value: input.Name},
				},
			})
		case agent.RoleUser:
			completionParams.Messages = append(completionParams.Messages, openai.ChatCompletionMessageParamUnion{
				OfUser: &openai.ChatCompletionUserMessageParam{
					Content: openai.ChatCompletionUserMessageParamContentUnion{
						OfString: param.Opt[string]{Value: input.Content.(string)},
					},
					Name: param.Opt[string]{Value: input.Name},
				},
			})
		}
	}

	res, err := d.client.Chat.Completions.New(ctx, completionParams, d.client.Options...)
	if err != nil {
		return "", err
	}

	fmt.Println("[INSOMNIUS][deepseek][THINKING]: ", res.RawJSON())

	return res.Choices[0].Message.Content, nil
}

// convertToOpenAITool converts agent.Tool to OpenAI tool format
func (d *DeepSeek) convertToOpenAITool(tool agent.Tool) openai.ChatCompletionToolUnionParam {
	// Convert agent.Tool parameters to OpenAI function parameters
	properties := make(map[string]interface{})
	required := []string{}

	for _, param := range tool.Parameters {
		properties[param.Name] = map[string]interface{}{
			"type":        param.Type,
			"description": param.Description,
		}
		required = append(required, param.Name)
	}

	function := shared.FunctionDefinitionParam{
		Name:        tool.Name,
		Description: param.Opt[string]{Value: tool.Description},
		Parameters: shared.FunctionParameters{
			"type":       "object",
			"properties": properties,
			"required":   required,
		},
	}

	return openai.ChatCompletionFunctionTool(function)
}
