package validation

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/go-playground/validator/v10"

	"gitlab.com/ecp-ci/jacamar-ci/internal/envkeys"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/jobtoken"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/rules"
)

const (
	outputMessage = `RunAs script raw output: %s`
)

type runAsCfg struct {
	env        []string
	file       string
	sha256     string
	targetUser string
}

type runAsScript struct {
	msg logging.Messenger
	runAsCfg
}

// RunAsInit values are used to established user context for the upcoming authorization.
type RunAsInit struct {
	// TargetUser is the user proposed account meant to replace the CurrentUser if approved
	// by the RunAs validation script.
	TargetUser string
	// CurrentUser is the currently identified local user account of the CI trigger user.
	// This can differ from the JWT UserLogin depending on configuration of the authorization,
	// and should be observed when attempting to approve a local user account.
	CurrentUser string
	Job         jobtoken.EstablishedContext
}

func (rs runAsScript) Execute(
	job jobtoken.EstablishedContext,
	username string,
	sysLog logging.SysLog,
) (over RunAsOverride, err error) {
	initializer, err := rs.runAsPrep(job, username)
	if err != nil {
		return over, err
	}

	ok, output := rs.invokeRunAsScript(rs.file, initializer, sysLog)

	// Always provide the full contents of the script's output for potential
	// debugging purposes.
	sysLog.Debugf(outputMessage, string(output))

	if err = parseScriptStdout(output, &over); err != nil {
		return over, err
	}

	if over.UserMsg != "" {
		rs.msg.Stderr("RunAs message: %s", over.UserMsg)
	}

	if !ok {
		if over.ErrorMsg != "" {
			return over, fmt.Errorf("script failed: %s", over.ErrorMsg)
		}

		// Default to the full output of the script being the error message. This
		// is obfuscated away from the users by default.
		return over, fmt.Errorf("script failed - raw output: %s", string(output))
	}

	return finalizeOverride(initializer, over)
}

//

func finalizeOverride(initializer RunAsInit, over RunAsOverride) (RunAsOverride, error) {
	if over.Username == "" {
		if initializer.TargetUser != "" {
			over.Username = initializer.TargetUser
		} else {
			over.Username = initializer.CurrentUser
		}
	}

	if err := over.validator(); err != nil {
		return RunAsOverride{}, err
	}

	return over, nil
}

func (rc runAsCfg) runAsPrep(job jobtoken.EstablishedContext, username string) (RunAsInit, error) {
	if username == "" {
		return RunAsInit{},
			errors.New("unexpected system error encountered, no current user can be identified")
	}

	err := fileStatus(rc.file, rc.sha256)

	return rc.create(job, username), err
}

func (rc runAsCfg) create(job jobtoken.EstablishedContext, username string) RunAsInit {
	ra := RunAsInit{
		TargetUser:  rc.targetUser,
		CurrentUser: username,
		Job:         job,
	}

	return ra
}

func runasEnv(initializer RunAsInit, sysLog logging.SysLog) []string {
	env := initializer.Job.Environment()
	identities := initializer.Job.UserIdentities()
	if len(identities) > 0 {
		sysLog.Infof("RunAs Identities found in Job: %s", identities)
	}

	env = append(env, []string{
		envkeys.RunAsTarget + "=" + initializer.TargetUser,
		envkeys.RunAsCurrent + "=" + initializer.CurrentUser,
	}...)

	return env
}

// invokeRunAsScript executes the provided script passing it the verifier and username
// as arguments ($ script verifier username), returning if true (exit status = 0)
// and  false (!=0) along with any stdout.
func (rc runAsCfg) invokeRunAsScript(script string, initializer RunAsInit, sysLog logging.SysLog) (bool, []byte) {
	var cmd *exec.Cmd
	/* #nosec */
	// launching subprocess with variables required
	if initializer.TargetUser != "" {
		sysLog.Infof("RunAs script target user: %s", initializer.TargetUser)
		cmd = exec.Command(script, initializer.TargetUser, initializer.CurrentUser)
	} else {
		cmd = exec.Command(script, initializer.CurrentUser)
	}

	tarEnv := rc.env
	tarEnv = append(tarEnv, runasEnv(initializer, sysLog)...)
	for _, val := range os.Environ() {
		// We want to avoid passing potential tokens to more processes than necessary.
		if !envparser.SupportedPrefix(val) {
			tarEnv = append(tarEnv, val)
		}
	}
	cmd.Env = tarEnv

	return runCommand(cmd)
}

// validator is used to ensure that all payload values confirm to Jacamar expectations.
func (ro RunAsOverride) validator() error {
	v := rules.NewValidator()

	// We only need to validate if a DataDir override is proposed.
	if ro.DataDir == "" {
		_ = v.RegisterValidation("directory", func(fl validator.FieldLevel) bool {
			return true
		})
	}

	return v.Struct(ro)
}
