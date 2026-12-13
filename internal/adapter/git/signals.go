package git

import (
	"context"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"gopher-pet/internal/domain"
)

// Retain predefined labels only, never source, raw imports or file names.
var indicators = map[string]*regexp.Regexp{
	"react_vue_ui":   regexp.MustCompile(`(?i)(["'](react|vue|svelte|@angular/|next/navigation)|\b(useState|useEffect|useRouter|createApp)\()`),
	"browser":        regexp.MustCompile(`\b(document\.|window\.|HTMLElement|localStorage\.)`),
	"server_api":     regexp.MustCompile(`(?i)(@nestjs/|["'](express|fastify|net/http|flask|django|fastapi)["'/]|@Controller\(|http\.Handle|@RestController)`),
	"database":       regexp.MustCompile(`(?i)(@prisma/client|typeorm|database/sql|sqlalchemy|mongoose|gorm.io|postgresql)`),
	"ai_sdk":         regexp.MustCompile(`(?i)(google.golang.org/(adk|genai)|langchain|langgraph|anthropic|openai|transformers)`),
	"agent_workflow": regexp.MustCompile(`(?i)(llmagent\.New|subagents:|agentexecutor|create_react_agent|sequentialagent|parallelagent|runner\.New\(runner\.Config)`),
}

func signals(files []string, patch string) domain.Signals {
	s := domain.Signals{}
	for _, name := range files {
		f := "/" + strings.ToLower(name)
		switch {
		case strings.Contains(f, "/.github/workflows/"), strings.HasSuffix(f, "/dockerfile"), strings.HasSuffix(f, ".tf"):
			s["deployment"] = 1
		case strings.Contains(f, "/api/"), strings.Contains(f, "/server/"), strings.HasSuffix(f, ".controller.ts"):
			s["api_path"] = 1
		case strings.Contains(f, "/components/"), strings.HasSuffix(f, ".tsx"), strings.HasSuffix(f, ".vue"), strings.HasSuffix(f, ".css"):
			s["ui_path"] = 1
		case strings.HasSuffix(f, ".sql"):
			s["database"] = 1
		}
	}
	for _, line := range strings.Split(patch, "\n") {
		if !strings.HasPrefix(line, "+") || strings.HasPrefix(line, "+++") {
			continue
		}
		for key, re := range indicators {
			if s[key] == 0 && re.MatchString(line) {
				s[key] = 1
			}
		}
	}
	return s
}

func collectSignals(c domain.Commit) domain.Signals {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "diff-tree", "--root", "--no-ext-diff", "--no-textconv", "--no-commit-id", "-r", "-p", "-U0", c.Hash, "--", "*.ts", "*.tsx", "*.js", "*.jsx", "*.vue", "*.py", "*.go", "*.java", "*.mjs")
	pipe, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return signals(c.Files, "")
	}
	b, _ := io.ReadAll(io.LimitReader(pipe, 256<<10))
	pipe.Close()
	_ = cmd.Wait()
	return signals(c.Files, string(b))
}
