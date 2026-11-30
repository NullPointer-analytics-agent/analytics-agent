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

func Run(tlaCode string, jarPath string, propertyID string) Result {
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
	if propertyID != "" {
		config += "INVARIANT " + propertyID + "\n"
	}

	err = os.WriteFile(cfgFile, []byte(config), 0644)
	if err != nil {
		return Result{Error: err}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		ctx,
		"java",
		"-cp",
		jarPath,
		"tlc2.TLC",
		"-deadlock",
		"-config",
		"Model.cfg",
		"Model.tla",
	)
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
