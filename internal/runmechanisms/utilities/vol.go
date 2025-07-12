package utilities

import (
	"fmt"
	"strings"

	"gitlab.com/ecp-ci/jacamar-ci/internal/augmenter"
	"gitlab.com/ecp-ci/jacamar-ci/internal/envparser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

func UserDefVolumes(envKey, volOpt string, msg logging.Messenger) string {
	vols, err := envparser.ContainerVolumes(envKey)
	if err != nil {
		msg.Warn(err.Error())
	}

	s := make([]string, len(vols))
	for k, v := range vols {
		s[k] = fmt.Sprintf("%s=%s", volOpt, v)
	}

	return augmenter.MustConstructUserArgs(strings.Join(s, " "))
}

// BuildsMount constructs '--bind=/src:<tar>' argument for the builds directory.
func BuildsMount(volOpt string, tarReq bool, env envparser.ExecutorEnv) (s string) {
	return mount(volOpt, env.BuildsDir, tarReq)
}

// CacheMount constructs '--bind=/src:<tar>' argument for the cache directory.
func CacheMount(volOpt string, tarReq bool, env envparser.ExecutorEnv) string {
	return mount(volOpt, combinePaths(env.CacheDir, env.ProjectPath), tarReq)
}

// ScriptMount constructs '--bind=/src:<tar>' argument for the script directory.
func ScriptMount(volOpt string, tarReq bool, env envparser.ExecutorEnv) string {
	return mount(volOpt, env.ScriptDir, tarReq)
}

//

func mount(volOpt, src string, tarReq bool) (s string) {
	if tarReq {
		s = fmt.Sprintf("%s=%s:%s", volOpt, src, src)
	} else {
		s = fmt.Sprintf("%s=%s", volOpt, src)
	}

	return augmenter.MustConstructUserArgs(s)
}

func combinePaths(f, l string) string {
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(f, "/"), strings.TrimPrefix(l, "/"))
}
