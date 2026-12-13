package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"google.golang.org/adk/agent"
	"google.golang.org/adk/agent/llmagent"
	"google.golang.org/adk/runner"
	"google.golang.org/adk/session"
	"google.golang.org/genai"

	"gopher-pet/internal/domain"
)

const instruction = `Classify the developer's recent work using counts of commits with each signal. Return one JSON object with only the field job.
react_vue_ui, browser, ui_path -> frontend. server_api, database, api_path -> backend.
Use fullstack when both frontend and backend are substantial. deployment -> devops.
ai_sdk -> ai_engineer. agent_workflow -> ai_orchestrator. Only select ai_orchestrator with explicit agent_workflow evidence.
Prefer the most frequent strong signals. Use unknown if no evidence.`

func (l Local) Analyze(ctx context.Context, signals domain.Signals) (string, error) {
	lock, err := os.OpenFile(filepath.Join(l.Dir, "analysis.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return "", err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", errors.New("이미 분석 중입니다")
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	for _, name := range []string{"frontend", "backend", "fullstack", "devops", "ai_engineer", "ai_orchestrator"} {
		if _, ok := domain.JobTitle(name, signals); ok {
			l.candidates = append(l.candidates, name)
		}
	}
	if len(l.candidates) == 0 {
		return "", errors.New("지원되는 직업 후보 없음")
	}
	classifier, err := llmagent.New(llmagent.Config{Name: "gopher_profiler", Instruction: instruction, Model: l})
	if err != nil {
		return "", err
	}
	r, err := runner.New(runner.Config{AppName: "gopher_pet", Agent: classifier, SessionService: session.InMemoryService(), AutoCreateSession: true})
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(signals)
	if err != nil {
		return "", err
	}
	msg := genai.NewContentFromText(fmt.Sprintf("Commit counts: %s. Choose one of %v. Return JSON.", data, l.candidates), genai.RoleUser)
	for event, err := range r.Run(ctx, "local", "", msg, agent.RunConfig{}) {
		if err != nil {
			return "", err
		}
		if event.ErrorCode != "" {
			return "", fmt.Errorf("ADK: %s %s", event.ErrorCode, event.ErrorMessage)
		}
		if !event.IsFinalResponse() || event.Content == nil {
			continue
		}
		for _, part := range event.Content.Parts {
			var result struct {
				Job string `json:"job"`
			}
			if part != nil && json.Unmarshal([]byte(part.Text), &result) == nil && result.Job != "" {
				return result.Job, nil
			}
		}
	}
	return "", errors.New("ADK 분석 결과가 없습니다")
}
