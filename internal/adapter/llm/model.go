package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"google.golang.org/adk/model"
	"google.golang.org/genai"
)

// Local implements ADK's single-turn model contract with a short-lived process.
type Local struct {
	Dir        string
	candidates []string
}

func (Local) Name() string { return modelName }

const schema = `{"type":"object","properties":{"job":{"type":"string","enum":%s}},"required":["job"],"additionalProperties":false}`

var response = regexp.MustCompile(`\{\s*"job"\s*:\s*"[a-z_]+"\s*\}`)

func (l Local) GenerateContent(ctx context.Context, req *model.LLMRequest, stream bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		text, err := l.complete(ctx, req)
		if err != nil {
			yield(nil, err)
			return
		}
		yield(&model.LLMResponse{Content: genai.NewContentFromText(text, genai.RoleModel), TurnComplete: true, FinishReason: genai.FinishReasonStop}, nil)
	}
}

func (l Local) complete(ctx context.Context, req *model.LLMRequest) (string, error) {
	path, err := os.ReadFile(marker(l.Dir))
	if err != nil {
		return "", err
	}
	var prompt strings.Builder
	appendText := func(c *genai.Content) {
		if c != nil {
			for _, part := range c.Parts {
				if part != nil {
					prompt.WriteString(part.Text)
					prompt.WriteByte('\n')
				}
			}
		}
	}
	if req.Config != nil {
		appendText(req.Config.SystemInstruction)
	}
	for _, c := range req.Contents {
		appendText(c)
	}
	allowed, _ := json.Marshal(l.candidates)
	cmd := exec.CommandContext(ctx, strings.TrimSpace(string(path)), "--offline", "-m", modelPath(l.Dir), "--single-turn", "--no-display-prompt", "--simple-io", "--color", "off", "--no-warmup", "--log-disable", "-c", "2048", "-n", "48", "--temp", "0", "--json-schema", fmt.Sprintf(schema, allowed), "-p", prompt.String())
	// Keep runtime configuration independent of the invoking repository.
	cmd.Dir = l.Dir
	cmd.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=/usr/bin:/bin", "LANG=en_US.UTF-8"}
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("llama-cli 실행 실패: %w", err)
	}
	matches := response.FindAll(out, -1)
	if len(matches) != 1 || !json.Valid(matches[0]) {
		return "", errors.New("llama-cli 직업 응답 형식 오류")
	}
	return string(matches[0]), nil
}
