package main

import (
	"context"
	"fmt"

	"github.com/insomnius/agent"
	"github.com/insomnius/agent/llm"
	"github.com/insomnius/agent/memory"
)

func main() {
	fmt.Println("Test insomnius agent...")

	llm := llm.NewDeepSeek("your key here")
	memory := memory.NewBuffer()

	runner := agent.NewRunner(llm, memory)
	output, err := runner.Run(context.Background(), "What is the capital of France?")

	fmt.Println(output)
	fmt.Println(err)
}
