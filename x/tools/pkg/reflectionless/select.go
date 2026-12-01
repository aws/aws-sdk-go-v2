package reflectionless

import (
	"fmt"
	"strconv"
	"strings"
)

func selectStructs(structs []Struct, mode, lineValue string) ([]Struct, error) {
	if mode == "" {
		mode = "file"
	}
	switch mode {
	case "file":
		return structs, nil
	case "struct":
		line, _ := strconv.Atoi(lineValue)
		for i, item := range structs {
			if item.Line >= line {
				return structs[i : i+1], nil
			}
		}
		return nil, fmt.Errorf("no struct declaration at or after GOLINE=%d", line)
	default:
		return nil, fmt.Errorf("invalid mode %q (want file or struct)", mode)
	}
}

func parseTargets(value string) ([]string, error) {
	if value == "" {
		value = "dynamodb"
	}
	seen := map[string]bool{}
	var targets []string
	for _, target := range strings.Split(value, ",") {
		target = strings.TrimSpace(target)
		if target != "dynamodb" && target != "streams" {
			return nil, fmt.Errorf("unsupported target %q", target)
		}
		if !seen[target] {
			seen[target] = true
			targets = append(targets, target)
		}
	}
	return targets, nil
}
