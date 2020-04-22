/*
	Add LICENSE details

	Package usertools is a generic catch-all package for the HPC Executor that is meant to support
	any range of functionality requires by CI user level job interaction, across multiple other
	internal run mechanisms and executors.
*/

package usertools

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

const (
	dirPermissions = 0700 // Permissions for any directory created.
)

// ScriptCreation ???
// TODO (paulbry) document
func ScriptCreation(path, env string) error {
	if path == "" {
		return fmt.Errorf("no path provied")
	}

	if err := os.MkdirAll(path, dirPermissions); err != nil {
		return err
	}

	contents := os.Getenv(env)
	if contents == "" {
		return fmt.Errorf("no script contents detected in environmental variables %s", env)
	}
	contents = updateScript(contents)

	scriptFile := filepath.Join(path, "script.bash")
	if err := ioutil.WriteFile(scriptFile, []byte(contents), 0700); err != nil {
		return err
	}

	return nil
}

// updateScript ???
// TODO (paulbry) document
// TODO (paulbry) address no-login shell option?
func updateScript(contents string) string {
	script := `#!/bin/bash --login
set -eo pipefail
set +o noclobber
%s
exit 0
`
	return fmt.Sprintf(script, contents)
}
