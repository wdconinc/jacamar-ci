package validation

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"gitlab.com/ecp-ci/jacamar-ci/internal/authuser/support"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/gitlabjwt"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/rules"
)

type runAsCfg struct {
	file       string
	sha256     string
	targetUser string
	federated  bool
}

type runAsScript struct {
	runAsCfg
}

func (rs runAsScript) Execute(
	jwtClaims gitlabjwt.Claims,
	curUsername string,
) (over support.RunAsOverride, err error) {
	if rs.federated && jwtClaims.FedUserName != "" {
		// A federated username is not a guarantee in the auth hash.
		curUsername = jwtClaims.FedUserName
	}

	initializer, err := rs.runAsCfg.runAsPrep(jwtClaims, curUsername)
	if err != nil {
		return over, err
	}

	ok, output := invokeRunAsScript(rs.file, initializer)
	if !ok {
		return over, fmt.Errorf("runas validation script failed: %s", output)
	}

	err = parseScriptStdout(output, &over)
	if err != nil {
		return over, err
	}

	return finalizeOverride(initializer, over, curUsername)
}

func finalizeOverride(
	initializer support.RunAsInit,
	over support.RunAsOverride,
	curUsername string,
) (support.RunAsOverride, error) {
	if over.Username == "" {
		if initializer.TargetUser != "" {
			over.Username = initializer.TargetUser
		} else {
			over.Username = curUsername
		}
	}

	if err := over.Validator(); err != nil {
		return support.RunAsOverride{}, err
	}

	return over, nil
}

func (rc runAsCfg) runAsPrep(
	jwtClaims gitlabjwt.Claims,
	curUsername string,
) (support.RunAsInit, error) {
	if curUsername == "" {
		return support.RunAsInit{},
			errors.New("unexpected system error encountered, no current user can be identified")
	}

	err := fileStatus(rc.file, rc.sha256)
	return rc.create(jwtClaims, curUsername), err
}

func (rc runAsCfg) create(
	jwtClaims gitlabjwt.Claims,
	curUsername string,
) support.RunAsInit {
	ra := support.RunAsInit{
		TargetUser:  rc.targetUser,
		CurrentUser: curUsername,
		JobJWT: support.JobJWT{
			JobID:       jwtClaims.JobID,
			NamespaceID: jwtClaims.NamespaceID,
			PipelineID:  jwtClaims.PipelineID,
			ProjectID:   jwtClaims.ProjectID,
			ProjectPath: jwtClaims.ProjectPath,
			UserEmail:   jwtClaims.UserEmail,
			UserID:      jwtClaims.UserID,
			UserLogin:   jwtClaims.UserLogin,
		},
	}

	if rc.federated {
		// Only need to provide if federation is enabled/expected.
		ra.AuthToken = jwtClaims.AuthToken
		ra.FedUsername = jwtClaims.FedUserName
	}

	return ra
}

// getRunAsUser attempts to find a user provided name in the custom executor
// provided environment. Nonexistent key/values will not results in an error.
func getRunAsUser(key string) (username string, err error) {
	if key != "" {
		username = strings.TrimSpace(os.Getenv(key))
	}

	v := validator.New()
	_ = v.RegisterValidation("username", rules.CheckUsername)
	err = v.Var(username, "username")

	return
}

// runasEnv builds environment to be append to the command for RunAs.
func runasEnv(initializer support.RunAsInit) []string {
	return cmdEnv(
		reflect.TypeOf(initializer),
		reflect.ValueOf(&initializer).Elem(),
	)
}

// invokeRunAsScript executes the provided script passing it the verifier and username
// as arguments ($ script verifier username), returning if true (exit status = 0)
// and  false (!=0) along with any stdout.
func invokeRunAsScript(
	script string,
	initializer support.RunAsInit,
) (bool, []byte) {
	var cmd *exec.Cmd
	if initializer.TargetUser != "" {
		cmd = exec.Command(script, initializer.TargetUser, initializer.CurrentUser)
	} else {
		cmd = exec.Command(script, initializer.CurrentUser)
	}

	// We want to avoid passing potential tokens to more process than necessary.
	tarEnv := runasEnv(initializer)
	for _, val := range os.Environ() {
		if !envparser.SupportedPrefix(val) {
			tarEnv = append(tarEnv, val)
		}
	}
	cmd.Env = tarEnv

	return runCommand(cmd)
}
