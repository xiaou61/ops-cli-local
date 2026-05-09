package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"ops-cli/internal/assistant"
	"ops-cli/internal/catalog"
	"ops-cli/internal/executor"
	"ops-cli/internal/safety"
	"ops-cli/internal/ui"
)

const version = "0.1.0"

type options struct {
	catalogPath string
	platform    string
	run         bool
	yes         bool
	timeout     time.Duration
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr, os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, stderr io.Writer, stdin io.Reader) error {
	if len(args) == 0 {
		printUsage(stdout)
		return nil
	}

	command := args[0]
	commandArgs := args[1:]

	switch command {
	case "ask":
		return runAsk(commandArgs, stdout, stdin)
	case "list":
		return runList(commandArgs, stdout)
	case "explain":
		return runExplain(commandArgs, stdout)
	case "version":
		fmt.Fprintf(stdout, "ops %s\n", version)
		return nil
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("未知命令: %s", command)
	}
}

func runAsk(args []string, stdout io.Writer, stdin io.Reader) error {
	opts, rest, err := parseOptions(args)
	if err != nil {
		return err
	}

	query := strings.TrimSpace(strings.Join(rest, " "))
	if query == "" {
		return errors.New("ask 需要自然语言描述，例如: ops ask \"查看 8080 端口占用\"")
	}

	loaded, err := catalog.Load(opts.catalogPath)
	if err != nil {
		return fmt.Errorf("加载命令知识库失败: %w", err)
	}

	suggestion, ok := assistant.New(loaded).Suggest(query, opts.platform)
	if !ok {
		return errors.New("没有匹配到合适命令，可以先用 ops list 查看本地知识库")
	}

	ui.PrintSuggestion(stdout, suggestion)
	if !opts.run {
		return nil
	}

	if err := safety.ValidateExecutable(suggestion.Command); err != nil {
		return err
	}

	if !opts.yes && !ui.Confirm(stdin, stdout, "确认执行以上命令吗") {
		return errors.New("已取消执行")
	}

	result, err := executor.Runner{Timeout: opts.timeout}.Run(context.Background(), suggestion.Command)
	if err != nil {
		return fmt.Errorf("执行命令失败: %w", err)
	}

	if result.Stdout != "" {
		fmt.Fprint(stdout, result.Stdout)
	}
	if result.Stderr != "" {
		fmt.Fprint(stdout, result.Stderr)
	}
	if result.TimedOut {
		return errors.New("命令执行超时")
	}
	if result.ExitCode != 0 {
		return fmt.Errorf("命令退出码: %d", result.ExitCode)
	}

	return nil
}

func runList(args []string, stdout io.Writer) error {
	opts, _, err := parseOptions(args)
	if err != nil {
		return err
	}

	loaded, err := catalog.Load(opts.catalogPath)
	if err != nil {
		return fmt.Errorf("加载命令知识库失败: %w", err)
	}

	for _, command := range loaded.Commands {
		if opts.platform != "" && !command.SupportsPlatform(opts.platform) {
			continue
		}
		fmt.Fprintf(stdout, "%-28s %-8s %-16s %s\n", command.ID, ui.RiskText(command.Risk), strings.Join(command.Platforms, ","), command.Title)
	}
	return nil
}

func runExplain(args []string, stdout io.Writer) error {
	opts, rest, err := parseOptions(args)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return errors.New("explain 需要一个命令 ID，例如: ops explain linux-port-process")
	}

	loaded, err := catalog.Load(opts.catalogPath)
	if err != nil {
		return fmt.Errorf("加载命令知识库失败: %w", err)
	}

	command, ok := loaded.Find(rest[0])
	if !ok {
		return fmt.Errorf("未找到命令 ID: %s", rest[0])
	}

	ui.PrintCommandDetail(stdout, command)
	return nil
}

func parseOptions(args []string) (options, []string, error) {
	opts := options{
		catalogPath: "catalog/commands.json",
		timeout:     60 * time.Second,
	}
	rest := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--run":
			opts.run = true
		case arg == "--yes" || arg == "-y":
			opts.yes = true
		case arg == "--catalog":
			value, next, err := nextValue(args, i, "--catalog")
			if err != nil {
				return options{}, nil, err
			}
			opts.catalogPath = value
			i = next
		case strings.HasPrefix(arg, "--catalog="):
			opts.catalogPath = strings.TrimPrefix(arg, "--catalog=")
		case arg == "--platform":
			value, next, err := nextValue(args, i, "--platform")
			if err != nil {
				return options{}, nil, err
			}
			opts.platform = value
			i = next
		case strings.HasPrefix(arg, "--platform="):
			opts.platform = strings.TrimPrefix(arg, "--platform=")
		case arg == "--timeout":
			value, next, err := nextValue(args, i, "--timeout")
			if err != nil {
				return options{}, nil, err
			}
			timeout, err := parseTimeout(value)
			if err != nil {
				return options{}, nil, err
			}
			opts.timeout = timeout
			i = next
		case strings.HasPrefix(arg, "--timeout="):
			timeout, err := parseTimeout(strings.TrimPrefix(arg, "--timeout="))
			if err != nil {
				return options{}, nil, err
			}
			opts.timeout = timeout
		case strings.HasPrefix(arg, "--"):
			return options{}, nil, fmt.Errorf("未知参数: %s", arg)
		default:
			rest = append(rest, arg)
		}
	}

	return opts, rest, nil
}

func nextValue(args []string, index int, flag string) (string, int, error) {
	next := index + 1
	if next >= len(args) || strings.HasPrefix(args[next], "--") {
		return "", index, fmt.Errorf("%s 需要一个值", flag)
	}
	return args[next], next, nil
}

func parseTimeout(value string) (time.Duration, error) {
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second, nil
	}
	timeout, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("timeout 格式无效: %s", value)
	}
	return timeout, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, `用法:
  ops ask "查看 8080 端口占用" [--platform windows|linux] [--run] [--yes]
  ops list [--platform windows|linux]
  ops explain <command-id>
  ops version

通用参数:
  --catalog <path>     指定命令知识库 JSON 文件，默认 catalog/commands.json
  --platform <name>    指定目标平台，默认使用当前系统
  --timeout <duration> 执行超时，例如 30s 或 2m，默认 60s
  --run               确认后执行生成的命令
  --yes, -y           跳过普通确认`)
}
