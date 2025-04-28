package augmenter

import (
	"fmt"
	"strings"

	"github.com/google/shlex"
)

// maxLenCLI defines a maximum length for any user proposed CLI.
const maxLenCLI = 8000

// ConstructUserArgs aims to support userspace command line interface input creation
// and provides best effort at shell quoting. This is not a replacement for running the
// resulting commands in userspace and simply aims to avoid supporting cases where
// difficult to address CI behaviors are introduced as workarounds to correct
// GitLab CI focused solutions.
func ConstructUserArgs(userArgs string) (string, error) {
	if len(userArgs) > maxLenCLI {
		return "", fmt.Errorf("proposed CLI len surpasses maximum %v", maxLenCLI)
	}

	s, err := shlex.Split(userArgs)
	if err != nil {
		return "", err
	}

	return cliBuilder(s)
}

func MustConstructUserArgs(userArgs string) string {
	out, _ := ConstructUserArgs(userArgs)
	return out
}

// BuildArgWithValue uses the provided key to the already split (using Shlex) slice
// to construct a single string. When in doubt or cases where a potential panic could
// occur an empty string will be returned.
func BuildArgWithValue(tar string, i int, split []string) string {
	if i > len(split) {
		return ""
	}

	if strings.HasPrefix(split[i], "--") {
		if strings.Contains(split[i], "=") {
			return split[i]
		} else if len(split) > i+1 {
			return strings.Join(split[i:i+2], " ")
		}
	} else {
		if split[i] == tar && len(split) > i+1 {
			return strings.Join(split[i:i+2], " ")
		}

		return split[i]
	}

	return ""
}

//

func cliBuilder(s []string) (string, error) {
	var sb strings.Builder
	sb.WriteString(" ")

	for _, v := range s {
		sb.WriteString(fmt.Sprintf("'%s' ", strings.ReplaceAll(v, "'", "")))
	}

	// Verify issues haven't been introduced.
	_, err := shlex.Split(sb.String())

	return strings.TrimSpace(sb.String()), err
}
