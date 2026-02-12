package ports

import "context"

type AIProvider interface {
	GenerateQuestion(ctx context.Context, content string) (string, error)
	EvaluateAnswer(ctx context.Context, question, userAnswer string) (string, error)
}
