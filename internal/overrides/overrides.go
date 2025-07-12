// Package overrides maintains implementations for behaviors that can greatly modify/replace
// GitLab Runner generated job scripts. These behaviors are meant to be invoked over the course
// of the 'jacamar' application's realization of the user's job.
package overrides

import (
	"regexp"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
)

const (
	newLine = `\n`
)

type initializer func(cfg, []Overrider) []Overrider

var initTars = []initializer{
	defaultInit,
	askpassInit,
	gitTokenInit,
	sshInit,
}

type Overrider interface {
	// ScriptPreAppend provides a series of lines that should be injected
	// prior to the 'eval' expression in any generated job script.
	ScriptPreAppend() []string
	// ModifyEval provides optional control over the runner generated script,
	// allowing direct modification of the 'eval' line. Care is given as substantial
	// modification could break jobs in unexpected way.
	ModifyEval(eval string) string
	// PreRunExec should be executed prior to any executor running a generated
	// scripts, will prepare any files/configurations in advance. This only
	// needs to occur within userspace (jacamar --no-auth).
	PreRunExec()
	// JobCleanup should run during the userspace realization of cleanup_exec.
	JobCleanup()
}

type cfg struct {
	env   envparser.ExecutorEnv
	gen   configure.General
	stage glstages.Stage
}

type primary struct {
	implementers []Overrider
}

func Initialize(stage glstages.Stage, env envparser.ExecutorEnv, gen configure.General) Overrider {
	i := make([]Overrider, 0)
	c := cfg{
		env:   env,
		gen:   gen,
		stage: stage,
	}

	for _, v := range initTars {
		i = v(c, i)
	}

	return primary{
		implementers: i,
	}
}

//

func (p primary) ScriptPreAppend() []string {
	s := make([]string, 0)
	for _, i := range p.implementers {
		s = append(s, i.ScriptPreAppend()...)
	}

	return s
}

func (p primary) ModifyEval(eval string) string {
	for _, i := range p.implementers {
		eval = i.ModifyEval(eval)
	}

	return eval
}

func (p primary) PreRunExec() {
	for _, i := range p.implementers {
		i.PreRunExec()
	}
}

func (p primary) JobCleanup() {
	for _, i := range p.implementers {
		i.JobCleanup()
	}
}

//

func containsAction(eval []string, expStr string, action func(string) string) []string {
	re := regexp.MustCompile(expStr)

	for i, val := range eval {
		loc := re.FindStringSubmatch(val)
		if len(loc) > 0 {
			eval[i] = action(val)
		}
	}

	return eval
}

func splitEval(e string) []string {
	return strings.Split(e, newLine)
}

func joinEval(e []string) string {
	return strings.Join(e, newLine)
}

func projDirGet() (string, bool) {
	projDir, found, err := envparser.GetUserVar(envkeys.CIProjectDir, "qualifiedDir")
	return projDir, (found && err == nil)
}
