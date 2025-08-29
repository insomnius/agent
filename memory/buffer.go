package memory

import (
	"context"

	"github.com/insomnius/agent"
)

type Buffer struct {
	histories []string
}

func NewBuffer() *Buffer {
	return &Buffer{
		histories: []string{},
	}
}

func (b *Buffer) Add(ctx context.Context, input agent.Input) error {
	return nil
}

func (b *Buffer) Histories(ctx context.Context) ([]string, error) {
	return b.histories, nil
}

func (b *Buffer) Search(ctx context.Context, query string) (string, error) {
	return "", nil
}
