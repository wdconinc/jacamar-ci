package jobtoken

import (
	"errors"
	"fmt"
	"time"

	"gitlab.com/ecp-ci/gljobctx-go"

	"gitlab.com/ecp-ci/jacamar-ci/internal/configure"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/glstages"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

type JobJWT struct {
	claims gljobctx.Claims
	req    envparser.RequiredEnv
}

func establishJWT(
	stage glstages.Stage,
	opt configure.Options,
	env envparser.ExecutorEnv,
) (*JobJWT, error) {
	expDelay, err := identifyExpDelay(stage, opt.Auth.JWTExpDelay, env.Username)
	if err != nil {
		return nil, err
	}

	claims, err := gljobctx.Options{
		JobID:               env.JobID,
		TLSCAFile:           opt.General.TLSCAFile,
		ExpDelay:            expDelay,
		ClaimsEnvValidation: true,
		RequiredAudience:    opt.Auth.JWTRequiredAud,
	}.ValidateJWT(env.CIJobJWT, env.ServerURL)
	if err != nil {
		if errors.Is(err, gljobctx.ErrorJWKS) {
			// In this case we want to notify the user of the error to better
			// clarify why the job might be failing.
			logging.NewMessenger().Error(err.Error())
		}

		err = fmt.Errorf(
			"unable to parse supplied id_token: %w",
			err,
		)
	}

	return &JobJWT{
		claims: claims,
		req:    env.RequiredEnv,
	}, err
}

func (j *JobJWT) Environment() []string {
	return j.claims.Environment()
}

func (j *JobJWT) PipelineID() string {
	return j.claims.PipelineID
}

func (j *JobJWT) ProjectID() string {
	return j.claims.ProjectID
}

func (j *JobJWT) ProjectPath() string {
	return j.claims.ProjectPath
}

func (j *JobJWT) PipelineSource() string {
	return j.claims.PipelineSource
}

func (j *JobJWT) DebugMsg() string {
	return fmt.Sprintf("key JWT claims: %+v", j.claims)
}

func (j *JobJWT) UserLogin() string {
	return j.claims.UserLogin
}

func (j *JobJWT) UserIdentities() []map[string]string {
	return j.claims.UserIdentities
}

func identifyExpDelay(stage glstages.Stage, expDelay, username string) (time.Duration, error) {
	if username == "" {
		// If there exists no username (indicating lack of stateful variables)
		// we do not allow an expired JWT.
		return 0, nil
	}

	// Treat both empty string and zero value as a desire to no allow any
	// expiration regardless of the stage.
	if expDelay != "" && expDelay != "0" && stage.JobCleanupStage() {
		return time.ParseDuration(expDelay)
	}

	// Default to not allowing any delay.
	return 0, nil
}
