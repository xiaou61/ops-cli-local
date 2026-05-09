package ui

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"ops-cli/internal/assistant"
	"ops-cli/internal/catalog"
)

func PrintSuggestion(w io.Writer, suggestion assistant.Suggestion) {
	fmt.Fprintf(w, "匹配命令: %s (%s)\n", suggestion.Entry.Title, suggestion.Entry.ID)
	fmt.Fprintf(w, "适用平台: %s\n", strings.Join(suggestion.Entry.Platforms, ", "))
	fmt.Fprintf(w, "风险等级: %s\n", RiskText(suggestion.Entry.Risk))
	fmt.Fprintf(w, "命令: %s\n", suggestion.Command)
	if suggestion.Entry.Explanation != "" {
		fmt.Fprintf(w, "解释: %s\n", suggestion.Entry.Explanation)
	}
	if message := assistant.MissingVariableMessage(suggestion.Missing); message != "" {
		fmt.Fprintf(w, "提示: %s\n", message)
	}
}

func PrintCommandDetail(w io.Writer, command catalog.Command) {
	fmt.Fprintf(w, "ID: %s\n", command.ID)
	fmt.Fprintf(w, "标题: %s\n", command.Title)
	fmt.Fprintf(w, "平台: %s\n", strings.Join(command.Platforms, ", "))
	fmt.Fprintf(w, "Shell: %s\n", command.Shell)
	fmt.Fprintf(w, "风险: %s\n", RiskText(command.Risk))
	fmt.Fprintf(w, "命令模板: %s\n", command.Command)
	if command.Description != "" {
		fmt.Fprintf(w, "描述: %s\n", command.Description)
	}
	if command.Explanation != "" {
		fmt.Fprintf(w, "解释: %s\n", command.Explanation)
	}
	if len(command.Intents) > 0 {
		fmt.Fprintf(w, "关键词: %s\n", strings.Join(command.Intents, ", "))
	}
}

func Confirm(in io.Reader, out io.Writer, prompt string) bool {
	fmt.Fprintf(out, "%s [y/N]: ", prompt)
	scanner := bufio.NewScanner(in)
	if !scanner.Scan() {
		return false
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	return answer == "y" || answer == "yes"
}

func RiskText(risk catalog.Risk) string {
	switch risk {
	case catalog.RiskSafe:
		return "安全"
	case catalog.RiskConfirm:
		return "需确认"
	case catalog.RiskDanger:
		return "高危"
	default:
		return string(risk)
	}
}
