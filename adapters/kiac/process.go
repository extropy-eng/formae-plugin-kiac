package kiac

import (
	"bytes"
	"os/exec"
	"sync"
	"time"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	"github.com/extropy-eng/formae-plugin-kiac/ports"
	lisette "github.com/ivov/lisette/prelude"
)

type ProcessState struct {
	done      bool
	error     lisette.Option[string]
	startedAt time.Time
	lock      sync.Mutex
}

type ProcessHandle struct {
	state *ProcessState
}

func (p *ProcessHandle) Snapshot() domain.ProcessSnapshot {
	p.state.lock.Lock()
	done := p.state.done
	error_ := p.state.error
	startedAt := p.state.startedAt
	p.state.lock.Unlock()
	return domain.ProcessSnapshot{
		Done:      done,
		Error:     error_,
		StartedAt: startedAt,
	}
}

func StartProcess(target domain.TargetConfig, args []string) ports.OperationHandle {
	state := ProcessState{
		done:      false,
		startedAt: time.Now(),
		lock:      sync.Mutex{},
	}
	handle := ProcessHandle{state: &state}
	stderr := bytes.Buffer{}
	command := exec.Command(target.KiacPath, args...)
	command.Stderr = &stderr
	command.WaitDelay = time.Second
	if err := command.Start(); err == nil {
		go func() {
			ret := command.Wait()
			var outcome lisette.Result[struct{}, error]
			if ret != nil {
				outcome = lisette.MakeResultErr[struct{}, error](ret)
			} else {
				outcome = lisette.MakeResultOk[struct{}, error](struct{}{})
			}
			state.lock.Lock()
			if outcome.Tag == lisette.ResultOk {
				state.done = true
			} else {
				err := outcome.ErrVal
				state.error = lisette.MakeOptionSome(domain.FirstNonEmpty([]string{stderr.String(), err.Error()}))
				state.done = true
			}
			state.lock.Unlock()
		}()
	} else {
		state.lock.Lock()
		state.error = lisette.MakeOptionSome(err.Error())
		state.done = true
		state.lock.Unlock()
	}
	return &handle
}
