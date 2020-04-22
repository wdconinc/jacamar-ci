/*
	Add LICENSE details
*/

package batch

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUpdateBatchScript(t *testing.T) {
	script := `#!/usr/bin/env bash
set -eo pipefail
set +o noclobber
  : | eval $'"est"\n'
exit 0
`

	t.Run("UpdateBatchScript", func(t *testing.T) {
		UpdateBatchScript(&script)
	})

	assert.Equal(t, script, `: | eval $'"est"\n'`)
}
