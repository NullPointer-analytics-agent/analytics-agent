package runner

import (
	"regexp"
	"strconv"
	"strings"
)

type Step struct {
	Number     int                    `json:"number"`
	Transition string                 `json:"transition,omitempty"`
	State      map[string]interface{} `json:"state"`
}

type Counterexample struct {
	Steps []Step `json:"steps"`
}

func ParseCounterexample(output string) *Counterexample {
	re := regexp.MustCompile(`^State (\d+): <([^>]+)>$`)
	lines := strings.Split(output, "\n")
	result := &Counterexample{
		Steps: []Step{},
	}
	var current *Step

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "Error: Invariant ") &&
			strings.HasSuffix(line, "is violated by the initial state:") {
			current = &Step{
				Number: 0,
				State:  make(map[string]interface{}),
			}
			continue
		}

		if match := re.FindStringSubmatch(line); match != nil {
			if current != nil {
				result.Steps = append(result.Steps, *current)
			}
			number, _ := strconv.Atoi(match[1])
			current = &Step{
				Number: number - 1,
				State:  make(map[string]interface{}),
			}
			if number > 1 {
				current.Transition = strings.Split(match[2], " line ")[0]
			}
			continue
		}

		if current == nil || line == "" {
			continue
		}
		if strings.HasPrefix(line, "Finished in ") {
			break
		}

		line = strings.TrimPrefix(line, "/\\ ")
		parts := strings.SplitN(line, " = ", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if strings.HasPrefix(value, `"`) {
			text, err := strconv.Unquote(value)
			if err == nil {
				current.State[name] = text
			}
		} else if value == "TRUE" || value == "FALSE" {
			current.State[name] = value == "TRUE"
		} else if n, err := strconv.Atoi(value); err == nil {
			current.State[name] = n
		}
	}

	if current != nil {
		result.Steps = append(result.Steps, *current)
	}
	if len(result.Steps) == 0 {
		return nil
	}
	return result
}
