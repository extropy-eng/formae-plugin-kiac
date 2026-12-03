package kiac

import (
	"bytes"
	"context"
	"os/exec"
	"time"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

type ProcResult struct {
	Stdout string
}

func RunKiac(ctx context.Context, target domain.TargetConfig, args []string) lisette.Result[ProcResult, domain.Failure] {
	stdout := bytes.Buffer{}
	stderr := bytes.Buffer{}
	command := exec.CommandContext(ctx, target.KiacPath, args...)
	command.Stdout = &stdout
	command.Stderr = &stderr
	if _, ok := ctx.Deadline(); ok {
		command.WaitDelay = time.Second
	}
	if err := command.Run(); err != nil {
		message := domain.FirstNonEmpty([]string{stderr.String(), err.Error()})
		return lisette.MakeResultErr[ProcResult, domain.Failure](domain.Fail(ClassifyError(message), message))
	}
	return lisette.MakeResultOk[ProcResult, domain.Failure](ProcResult{Stdout: stdout.String()})
}
