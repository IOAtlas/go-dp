// 运行 go run scripts/generate_meta.go 汇总各设计模式的元数据。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var categories = map[int]struct{ name, nameZH string }{
	1: {"Creational Patterns", "创建型模式"},
	2: {"Structural Patterns", "结构型模式"},
	3: {"Behavioral Patterns", "行为型模式"},
	4: {"Concurrency Patterns", "并发模式"},
	5: {"Go Idioms", "Go 惯用法"},
}

type patternMeta struct {
	Name     string `json:"name"`
	NameZH   string `json:"name_zh"`
	Category int    `json:"category"`
}

type pattern struct {
	Name       string `json:"name"`
	NameZH     string `json:"name_zh"`
	Category   string `json:"category"`
	CategoryZH string `json:"category_zh"`
	Path       string `json:"path"`
}

func readPattern(file string) (pattern, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return pattern{}, err
	}
	var meta patternMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return pattern{}, fmt.Errorf("%s: %w", file, err)
	}
	if strings.TrimSpace(meta.Name) == "" || strings.TrimSpace(meta.NameZH) == "" {
		return pattern{}, fmt.Errorf("%s 的 name 和 name_zh 必须是非空字符串", file)
	}
	category, ok := categories[meta.Category]
	if !ok {
		return pattern{}, fmt.Errorf("%s 的 category 必须是 1 到 5 的整数，当前值为 %d", file, meta.Category)
	}
	return pattern{
		Name:       meta.Name,
		NameZH:     meta.NameZH,
		Category:   category.name,
		CategoryZH: category.nameZH,
		Path:       filepath.Base(filepath.Dir(file)),
	}, nil
}

func generate(root string) error {
	// os.ReadDir 按目录名排序，确保每次生成的顺序一致。
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var patterns []pattern
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") {
			continue
		}
		p, err := readPattern(filepath.Join(root, name, "meta.json"))
		if os.IsNotExist(err) {
			// 模式目录包含 README.md，缺少元数据时应报错。
			if _, statErr := os.Stat(filepath.Join(root, name, "README.md")); os.IsNotExist(statErr) {
				continue
			}
		}
		if err != nil {
			return err
		}
		patterns = append(patterns, p)
	}
	if len(patterns) == 0 {
		return fmt.Errorf("未找到设计模式的元数据")
	}

	data, err := json.MarshalIndent(patterns, "", "  ")
	if err != nil {
		return err
	}
	output := filepath.Join(root, "meta.json")
	if err := os.WriteFile(output, append(data, '\n'), 0644); err != nil {
		return err
	}
	fmt.Printf("已将 %d 个设计模式汇总到 %s\n", len(patterns), output)
	return nil
}

func main() {
	_, file, _, _ := runtime.Caller(0)
	if err := generate(filepath.Dir(filepath.Dir(file))); err != nil {
		fmt.Fprintln(os.Stderr, "生成失败：", err)
		os.Exit(1)
	}
}
