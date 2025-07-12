// Package envkeys maintains constants for all potentially required environment
// variable keys.
package envkeys

const (
	// CustomBuildsDir key for user proposed build directory location.
	CustomBuildsDir = "CUSTOM_CI_BUILDS_DIR"
	// RunAsTarget user proposed target (unverified) target for downscoping.
	RunAsTarget = "RUNAS_TARGET_USER"
	// RunAsCurrent the currently identified target for downscoping.
	RunAsCurrent = "RUNAS_CURRENT_USER"

	/*
		Stateful Jacamar CI variables
	*/

	JacamarBuildsDir = StatefulEnvPrefix + "BUILDS_DIR"
	// JacamarLimitedDir key indicates the user wants to leverage the optional limit_build_dir
	// feature for their CI job.
	JacamarLimitedDir = "JACAMAR_LIMITED_DIR"
	// JacamarNoProfile key indicates the users wishes to have a minimum Bash shell.
	JacamarNoProfile = "JACAMAR_NO_BASH_PROFILE"
	// JacamarShell key to indicate to user profile Jacamar CI is in use.
	JacamarShell = StatefulEnvPrefix + "SHELL"
	// RunnerTimeout key for stateful runner timeout, string duration.
	RunnerTimeout = StatefulEnvPrefix + "RUNNER_TIMEOUT"
	// ScriptContentsPrefix is the prefix for all environment variables set with encoded
	// script contents.
	ScriptContentsPrefix = "JACAMAR_SCRIPT_CONTENTS_"
	// StatefulEnvPrefix is the required application defined prefix for stateful (e.g. job)
	// environment variables.
	StatefulEnvPrefix = "JACAMAR_CI_"

	/*
		GitLab defined variables
	*/

	// BuildExitCode is the key for the preferred build failure exit status.
	BuildExitCode = "BUILD_FAILURE_EXIT_CODE"
	// BuildExitFile key indicating where the file containing the exit code should be stored.
	BuildExitFile  = "BUILD_EXIT_CODE_FILE"
	CIRunnerVer    = "CI_RUNNER_VERSION"
	CISSHHost      = "CI_SERVER_SHELL_SSH_HOST"
	CISSHPort      = "CI_SERVER_SHELL_SSH_PORT"
	GitTrace       = "GIT_TRACE"
	GitAskpass     = "GIT_ASKPASS"
	CIProjectDir   = "CI_PROJECT_DIR"
	TempProjectDir = "RUNNER_TEMP_PROJECT_DIR"
	ConcurrentID   = "CI_CONCURRENT_PROJECT_ID"
	// UserEnvPrefix is the expected runner defined prefix for all environment variables
	// provided to the custom executor driver.
	UserEnvPrefix = "CUSTOM_ENV_"
	// SysExitCode is the key for the preferred system failure exit status.
	SysExitCode = "SYSTEM_FAILURE_EXIT_CODE"
	// JobResponse location for the CI job response file with full payload contents. This
	// is only accessible by the auth user.
	JobResponse            = "JOB_RESPONSE_FILE"
	FFGitUrlsWithoutTokens = "FF_GIT_URLS_WITHOUT_TOKENS" // #nosec: G101

	/*
		Executor
	*/

	// CopySchedulerLogs key for user proposed location to copy batch scheduling related logs.
	CopySchedulerLogs = "COPY_SCHEDULER_LOGS"
	// SchedulerAction key allows for more directly influence of a batch executor and how jobs
	// are submitted to the underlying scheduling system. The exact behavior is unique to
	// each executor type.
	SchedulerAction    = "JACAMAR_SCHEDULER_ACTION"
	SchedulerActionOLD = "SCHEDULER_ACTION"
	// SchedulerJobKey allows for influence how jobs are named when they are submitted,
	// managed, and closed when using a non-standard action. It highly advised users
	// specify a unique key but there is no way to enforce this.
	SchedulerJobKey    = "JACAMAR_SCHEDULER_JOB_KEY"
	SchedulerJobKeyOLD = "SCHEDULER_JOB_KEY"
	// SchedulerJobPrefix key is a user defined prefix for name for a scheduled job.
	SchedulerJobPrefix    = "JACAMAR_SCHEDULER_JOB_PREFIX"
	SchedulerJobPrefixOLD = "SCHEDULER_JOB_PREFIX"
	// SchedulerSignal optional key allowing users to declare custom signal (name
	// or number) sent to the scheduler when a job is canceled.
	SchedulerSignal    = "JACAMAR_SCHEDULER_CANCEL_SIGNAL"
	SchedulerSignalOLD = "SCHEDULER_CANCEL_SIGNAL"
	// SchedulerOutputLocation will be optionally observed during select states to allow
	// users to override defaults job output locations.
	SchedulerOutputLocation    = "JACAMAR_SCHEDULER_OUTPUT_LOCATION"
	SchedulerOutputLocationOLD = "SCHEDULER_OUTPUT_LOCATION"
	// JacamarDisableDynamic key indicating dynamic argument should be skipped.
	JacamarDisableDynamic = "JACAMAR_DISABLE_DYNAMIC"
	// SchedulerDebug should be used to indicate the user wish to expose details regarding
	// the interactions with the scheduler where possible.
	SchedulerDebug = "JACAMAR_SCHEDULER_DEBUG"
	// SchedulerStateArgs offers a mechanism to users they can leverage to inject custom
	// arguments into commands used to identify job state. User provided values take
	// precedence over any dynamically identified values and places the responsibility of
	// ensuring the command is successful on the user.
	SchedulerStateArgs = "JACAMAR_SCHEDULER_STATE_ARGS"
	// SchedulerStopArgs same reasonable as SchedulerStateArgs but for job cancellation.
	SchedulerStopArgs = "JACAMAR_SCHEDULER_STOP_ARGS"

	/*
		RunMechanism
	*/

	// JacamarNoMechanism key for a user defined variable requesting no non-standard
	// run_mechanism is used.
	JacamarNoMechanism = "JACAMAR_CI_NO_MECHANISM"
	// JacamarHostname key defines a user defined hostname for a container run_mechanism.
	JacamarHostname = "JACAMAR_CI_HOSTNAME"
	// JacamarRunMechanism key indicates the target for a user proposed run_mechanism.
	JacamarRunMechanism = "JACAMAR_RUN_MECHANISM"
	ApptainerArgs       = "JACAMAR_CI_APPTAINER_ARGS"
	CharliecloudArgs    = "JACAMAR_CI_CHARLIECLOUD_ARGS"
	PodmanArgs          = "JACAMAR_CI_PODMAN_ARGS"

	/*
		General user options
	*/

	// MaxBuildDir key indicates the user override for the 'general.max_build_dir'
	// configuration.
	MaxBuildDir = "JACAMAR_MAX_BUILD_DIR"

	/*
		User driven [Feature Flag]
	*/

	// FFSacctJSON user enabled support for 'batch.ff_sacct_json'.
	FFSacctJSON = "FF_JACAMAR_SACCT_JSON"
	// FFDisableAddArgs provides users the ability to disable additional arguments from being injected
	// into state/stop commands as identified by Jacamar based upon identified SCHEDULER_PARAMETERS.
	// Currently this is only observed within the Slurm executor.
	FFDisableAddArgs = "FF_JACAMAR_SCHEDULER_DISABLE_ADD_ARGS"
	// FFGitInteractive enables testing features that modify the get_sources script to improve interactions
	// with the new versions of Git as well as the runner.
	FFGitInteractive = "FF_GIT_INTERACTIVE"
	// FFGitSSHOverride overrides runner generated get_sources scripts to use ssh for any
	// Git related actions, relying on the user's local keys.
	FFGitSSHOverride = "FF_JACAMAR_GIT_SSH"
)
