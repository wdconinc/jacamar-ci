package podman

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/pkg/configure"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/pkg/logging"
)

const (
	podmanApp   = "podman"
	authFileKey = "REGISTRY_AUTH_FILE"

	authOpt       = "--authfile"
	entrypointOpt = "--entrypoint"
	pullOpt       = "--pull"
	rmOpt         = "--rm"
	volumeOpt     = "--volume"
	terminalOpt   = "--tty"
)

// getImage for the appropriate stage based upon configuration.
func getImage(env envparser.ExecutorEnv, gen configure.General, stage string) string {
	if userRunStage(stage) {
		return userImage(gen, env)
	}

	return gen.Podman.RunnerImage
}

func userImage(gen configure.General, env envparser.ExecutorEnv) string {
	if env.StatefulEnv.ImageName == "" {
		return gen.Podman.DefaultImage
	}

	return env.StatefulEnv.ImageName
}

func userNotification(
	env envparser.ExecutorEnv,
	gen configure.General,
	msg logging.Messenger,
) {
	msg.Notify("Podman support enabled")
	msg.Stdout("Target Image: %s", userImage(gen, env))
	if gen.Podman.RunnerImage != "" {
		msg.Stdout("Runner Image: %s", gen.Podman.RunnerImage)
	}

	if gen.Podman.StepScriptOnly {
		msg.Stdout("Utilization limited to step_script/build_script only")
	}
	if gen.Podman.UserVolumeVariable != "" {
		msg.Stdout(
			"User volume mounting supported with %s* variables",
			gen.Podman.UserVolumeVariable,
		)
	}
}

func buildOptions(
	gen configure.General,
	env envparser.ExecutorEnv,
	stage string,
) (options string) {
	var sharedOptions string

	if userRunStage(stage) {
		options = strings.Join(gen.Podman.CustomOptions, " ")
		if len(gen.Podman.CustomEntryPoint) > 0 {
			sharedOptions = identifyEntrypoint(gen.Podman.CustomEntryPoint)
		} else if env.StatefulEnv.ImageEntryPoint != "" {
			sharedOptions = identifyEntrypoint(strings.Split(env.StatefulEnv.ImageEntryPoint, ","))
		}
	} else {
		options = strings.Join(gen.Podman.RunnerOptions, " ")
		sharedOptions = identifyEntrypoint(gen.Podman.RunnerEntryPoint)
	}

	options += sharedOptions

	return
}

func identifyEntrypoint(cfg []string) string {
	if len(cfg) == 0 {
		return ""
	}

	var sb strings.Builder
	if len(cfg) == 1 {
		sb.WriteString(cfg[0])
	} else {
		sb.WriteString(fmt.Sprintf("[\"%s\"", cfg[0]))
		for _, v := range cfg[1:] {
			sb.WriteString(fmt.Sprintf(",\"%s\"", v))
		}
		sb.WriteString("]")
	}

	return fmt.Sprintf(" %s '%s'", entrypointOpt, sb.String())
}

// buildPodmanRun generates a "podman run" command string.
func buildPodmanRun(
	gen configure.General,
	env envparser.ExecutorEnv,
	msg logging.Messenger,
	image,
	options,
	stage string,
) string {
	var sb strings.Builder

	sb.WriteString(podmanApplication(gen))
	sb.WriteString(" run")
	sb.WriteString(buildsMountOpt(env))
	sb.WriteString(cacheMountOpt(env))
	sb.WriteString(scriptMountOpt(env))
	sb.WriteString(userDefVolumes(gen, msg))
	sb.WriteString(authFileOpt(env, stage))
	sb.WriteString(" " + options)
	sb.WriteString(rmContainerOpt(gen))
	sb.WriteString(imagePullOpt(env, gen, stage))
	sb.WriteString(fmt.Sprintf(" %s %s", terminalOpt, image))

	return sb.String()
}

// podmanApplication returns the correct fully qualified path.
func podmanApplication(gen configure.General) string {
	if gen.Podman.ApplicationPath != "" {
		path := filepath.Clean(strings.TrimSpace(gen.Podman.ApplicationPath))
		f, _ := os.Stat(path)
		// We may not be able to verify the file path exists. It is trusted
		// that when that occurs the admin configuration is accurate.
		if f != nil && f.IsDir() {
			if !strings.HasSuffix(gen.Podman.ApplicationPath, "/") {
				path += "/"
			}
			path += podmanApp
		}

		return path
	}

	path, err := exec.LookPath(podmanApp)
	if err == nil {
		path, err = filepath.Abs(path)
		if err == nil {
			return path
		}
	}

	// Fallback to the default location for most deployments.
	return "/usr/bin/" + podmanApp
}

func buildsMountOpt(env envparser.ExecutorEnv) string {
	return fmt.Sprintf(
		" %s '%s:%s:Z'",
		volumeOpt,
		env.StatefulEnv.BuildsDir,
		env.StatefulEnv.BuildsDir,
	)
}

func cacheMountOpt(env envparser.ExecutorEnv) string {
	cacheDir := env.StatefulEnv.CacheDir + "/" + env.StatefulEnv.ProjectPath
	return fmt.Sprintf(" %s '%s:%s:z'", volumeOpt, cacheDir, cacheDir)
}

func scriptMountOpt(env envparser.ExecutorEnv) string {
	return fmt.Sprintf(
		" %s '%s:%s:Z'",
		volumeOpt,
		env.StatefulEnv.ScriptDir,
		env.StatefulEnv.ScriptDir,
	)
}

func rmContainerOpt(gen configure.General) string {
	if gen.Podman.DisableContainerRemoval {
		return ""
	}
	return " " + rmOpt
}

func imagePullOpt(env envparser.ExecutorEnv, gen configure.General, stage string) string {
	var tarPolicy string
	if userRunStage(stage) {
		// We need to translate the GitLab runner defined policies
		// to those Podman will observe when required.
		switch env.PullPolicy {
		case "if-not-present":
			tarPolicy = "missing"
		default:
			tarPolicy = env.PullPolicy
		}
	} else {
		tarPolicy = gen.Podman.RunnerPullPolicy
	}

	if tarPolicy == "" {
		return ""
	}

	return fmt.Sprintf(" %s '%s'", pullOpt, tarPolicy)
}

func userDefVolumes(gen configure.General, msg logging.Messenger) string {
	vols, err := envparser.UserVolumes(gen)
	if err != nil {
		msg.Warn(err.Error())
	}

	var sb strings.Builder
	for _, v := range vols {
		sb.WriteString(fmt.Sprintf(" %s '%s'", volumeOpt, v))
	}

	return sb.String()
}

// userRunStage identifies stages where a user defined image would be appropriate.
func userRunStage(stage string) bool {
	is := map[string]bool{
		"step_script":  true,
		"build_script": true,
		"after_script": true,
	}
	return is[stage]
}
