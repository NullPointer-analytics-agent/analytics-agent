package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type Result struct {
	Output string
	Error  error
}

func Run(
	tlaCode string,
	jarPath string,
	propertyID string,
	propertyType string,
) Result {
	absoluteJarPath, err := filepath.Abs(jarPath)
	if err != nil {
		return Result{Error: err}
	}
	dir, err := os.MkdirTemp("", "modelchecker-")
	if err != nil {
		return Result{Error: err}
	}
	defer os.RemoveAll(dir)
	tlaFile := filepath.Join(dir, "Model.tla")
	cfgFile := filepath.Join(dir, "Model.cfg")
	err = os.WriteFile(tlaFile, []byte(tlaCode), 0644)
	if err != nil {
		return Result{Error: err}
	}
	config := "SPECIFICATION Spec\n"
	switch propertyType {
	case "invariant", "forbidden_state", "reachable", "reachable_terminal":
		config += "INVARIANT " + propertyID + "\n"
	case "deadlock_free":
	default:
		return Result{
			Error: fmt.Errorf(
				"unsupported property type: %s",
				propertyType,
			),
		}
	}
	err = os.WriteFile(cfgFile, []byte(config), 0644)
	if err != nil {
		return Result{Error: err}
	}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()
	args := []string{
		"-cp",
		absoluteJarPath,
		"tlc2.TLC",
	}
	if propertyType != "deadlock_free" {
		args = append(args, "-deadlock")
	}
	args = append(
		args,
		"-config",
		"Model.cfg",
		"Model.tla",
	)
	cmd := exec.CommandContext(ctx, "java", args...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return Result{
			Output: string(output),
			Error:  fmt.Errorf("TIMEOUT"),
		}
	}
	return Result{
		Output: string(output),
		Error:  err,
	}
}
