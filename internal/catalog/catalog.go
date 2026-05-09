package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type Risk string

const (
	RiskSafe    Risk = "safe"
	RiskConfirm Risk = "confirm"
	RiskDanger  Risk = "danger"
)

type Variable struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Pattern     string `json:"pattern"`
}

type Command struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Intents     []string   `json:"intents"`
	Platforms   []string   `json:"platforms"`
	Shell       string     `json:"shell"`
	Command     string     `json:"command"`
	Risk        Risk       `json:"risk"`
	Explanation string     `json:"explanation"`
	Variables   []Variable `json:"variables"`
}

type Catalog struct {
	Commands []Command `json:"commands"`
}

func Load(path string) (Catalog, error) {
	file, err := os.Open(path)
	if err != nil {
		return Catalog{}, err
	}
	defer file.Close()

	return LoadReader(file)
}

func LoadReader(reader io.Reader) (Catalog, error) {
	var catalog Catalog
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&catalog); err != nil {
		return Catalog{}, err
	}
	if err := catalog.Validate(); err != nil {
		return Catalog{}, err
	}

	return catalog, nil
}

func (c Catalog) Validate() error {
	if len(c.Commands) == 0 {
		return errors.New("命令知识库为空")
	}

	seen := map[string]struct{}{}
	for _, command := range c.Commands {
		if strings.TrimSpace(command.ID) == "" {
			return errors.New("命令 ID 不能为空")
		}
		if _, ok := seen[command.ID]; ok {
			return fmt.Errorf("命令 ID 重复: %s", command.ID)
		}
		seen[command.ID] = struct{}{}

		if strings.TrimSpace(command.Title) == "" {
			return fmt.Errorf("命令 %s 缺少标题", command.ID)
		}
		if len(command.Intents) == 0 {
			return fmt.Errorf("命令 %s 缺少意图关键词", command.ID)
		}
		if len(command.Platforms) == 0 {
			return fmt.Errorf("命令 %s 缺少平台信息", command.ID)
		}
		if strings.TrimSpace(command.Command) == "" {
			return fmt.Errorf("命令 %s 缺少命令模板", command.ID)
		}
		if !validRisk(command.Risk) {
			return fmt.Errorf("命令 %s 风险等级无效: %s", command.ID, command.Risk)
		}
		for _, variable := range command.Variables {
			if strings.TrimSpace(variable.Name) == "" {
				return fmt.Errorf("命令 %s 存在空变量名", command.ID)
			}
		}
	}

	return nil
}

func (c Catalog) Find(id string) (Command, bool) {
	for _, command := range c.Commands {
		if command.ID == id {
			return command, true
		}
	}
	return Command{}, false
}

func (c Command) SupportsPlatform(platform string) bool {
	platform = NormalizePlatform(platform)
	for _, candidate := range c.Platforms {
		candidate = NormalizePlatform(candidate)
		if candidate == "all" || candidate == platform {
			return true
		}
		if candidate == "unix" && (platform == "linux" || platform == "darwin") {
			return true
		}
	}
	return false
}

func NormalizePlatform(platform string) string {
	return strings.ToLower(strings.TrimSpace(platform))
}

func validRisk(risk Risk) bool {
	switch risk {
	case RiskSafe, RiskConfirm, RiskDanger:
		return true
	default:
		return false
	}
}
