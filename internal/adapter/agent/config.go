// Package agent manages opt-in, per-user command hooks.
package agent

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

type provider struct {
	name, config string
	events       []string
}

var providers = []provider{
	{"codex", ".codex/hooks.json", []string{"Stop", "PostToolUse", "SubagentStop"}},
	{"claude", ".claude/settings.json", []string{"Stop", "PostToolUse", "SubagentStop"}},
	{"gemini", ".gemini/settings.json", []string{"AfterAgent", "AfterTool"}},
}

type object = map[string]any

func group(p provider, event string) object {
	// Pass only constants. Do not read agent stdin or expose game output.
	cmd := fmt.Sprintf(`"$HOME/.local/bin/gopher-pet" agent-event %s %s </dev/null >/dev/null 2>&1 || :; printf '{}\n'`, p.name, event)
	timeout := "5"
	if p.name == "gemini" {
		timeout = "5000"
	}
	return object{"hooks": []any{object{"type": "command", "command": cmd, "timeout": json.Number(timeout)}}}
}

// Match only entire entries we own. Keep all other hooks in their original order.
func edit(data []byte, p provider, action string) ([]byte, int, error) {
	if !json.Valid(data) {
		return nil, 0, errors.New("유효한 JSON 설정이 아닙니다")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root object
	if err := dec.Decode(&root); err != nil || root == nil {
		return nil, 0, errors.New("설정 객체가 필요합니다")
	}
	hooks := object{}
	if raw, ok := root["hooks"]; ok {
		var valid bool
		hooks, valid = raw.(object)
		if !valid {
			return nil, 0, errors.New("hooks 형식이 올바르지 않습니다")
		}
	}
	count := 0
	changed := false
	for _, event := range p.events {
		var groups []any
		if raw, ok := hooks[event]; ok {
			var valid bool
			groups, valid = raw.([]any)
			if !valid {
				return nil, 0, fmt.Errorf("%s 설정이 배열이 아닙니다", event)
			}
		}
		expected := group(p, event)
		found := false
		kept := make([]any, 0, len(groups))
		for _, entry := range groups {
			if reflect.DeepEqual(entry, expected) {
				found = true
				if action == "remove" {
					continue
				}
			}
			kept = append(kept, entry)
		}
		if found && action == "remove" {
			changed = true
			if len(kept) == 0 {
				delete(hooks, event)
			} else {
				hooks[event] = kept
			}
		} else if !found && action == "setup" {
			hooks[event] = append(groups, expected)
			count++
			changed = true
		} else if found {
			count++
		}
	}
	if !changed {
		return data, count, nil
	}
	if len(hooks) == 0 {
		delete(root, "hooks")
	} else {
		root["hooks"] = hooks
	}
	out, err := json.MarshalIndent(root, "", "  ")
	return append(out, '\n'), count, err
}
