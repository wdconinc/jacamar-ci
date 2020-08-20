package command

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type signalTests struct {
	a   *AbstractCommander
	cmd *exec.Cmd

	mockInteraction func(*exec.Cmd, chan struct{}, *AbstractCommander)

	assertCommand func(*testing.T, *exec.Cmd)
	assertAbsMech func(*testing.T, *AbstractCommander)
}

func TestAbstractCommander_MonitorSignal(t *testing.T) {
	tests := map[string]signalTests{
		"completed (done) without signal received": {
			a: &AbstractCommander{},
			mockInteraction: func(cmd *exec.Cmd, done chan struct{}, a *AbstractCommander) {
				time.Sleep(10 * time.Second)
				close(done)
			},
			assertAbsMech: func(t *testing.T, a *AbstractCommander) {
				assert.False(t, a.TermCaptured)
			},
		},
		"signal identified, TermCaptured (use notifyProcess)": {
			a: &AbstractCommander{},
			mockInteraction: func(cmd *exec.Cmd, done chan struct{}, a *AbstractCommander) {
				time.Sleep(10 * time.Second)
				proc := &os.Process{
					Pid: os.Getpid(),
				}
				notifyProcess(proc)
			},
			assertAbsMech: func(t *testing.T, a *AbstractCommander) {
				assert.True(t, a.TermCaptured)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			done := make(chan struct{})
			if tt.mockInteraction != nil {
				go tt.mockInteraction(tt.cmd, done, tt.a)
			}

			tt.a.MonitorSignal(done)

			if tt.assertAbsMech != nil {
				tt.assertAbsMech(t, tt.a)
			}
		})
	}
}

func TestAbstractCommander_MonitorTermination(t *testing.T) {
	tests := map[string]signalTests{
		"nil command argument provided": {
			a:   &AbstractCommander{},
			cmd: nil,
		},
		"nil process argument provided": {
			a: &AbstractCommander{},
			cmd: &exec.Cmd{
				Process: nil,
			},
			mockInteraction: func(cmd *exec.Cmd, done chan struct{}, a *AbstractCommander) {
				time.Sleep(10 * time.Second)
				a.Mutex.Lock()
				a.TermCaptured = true
				a.Mutex.Unlock()
			},
		},
		"completed (done) without signal received": {
			a:   &AbstractCommander{},
			cmd: &exec.Cmd{},
			mockInteraction: func(cmd *exec.Cmd, done chan struct{}, a *AbstractCommander) {
				time.Sleep(10 * time.Second)
				close(done)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			done := make(chan struct{})
			if tt.mockInteraction != nil {
				go tt.mockInteraction(tt.cmd, done, tt.a)
			}

			tt.a.MonitorTermination(tt.cmd, done)
		})
	}
}
