package basic

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/golang/mock/gomock"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_authuser"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_command"
)

// basicTests are as the name of the package implies since there is
// little done to influence the provided job script/commands. However,
// we still need to verify expected functionality at all time.
type basicTests struct {
	src  string
	dest string
	dir  string
	auth *mock_authuser.MockAuthorized
	cmdr *mock_command.MockCommander
	msg  logging.Messenger

	assertError  func(*testing.T, error)
	assertString func(*testing.T, string)
}

func TestNewMechanism(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	stdin := "stdin"
	script := "script"

	mCmdr := mock_command.NewMockCommander(ctrl)
	mCmdr.EXPECT().PipeOutput(stdin + " " + script).Return(nil).Times(1)
	mCmdr.EXPECT().PipeOutput(stdin).Return(nil).Times(1)
	mCmdr.EXPECT().ReturnOutput(stdin+" "+script).Return("out", nil).Times(1)
	mCmdr.EXPECT().ReturnOutput(stdin).Return("out", nil).Times(1)
	mCmdr.EXPECT().CommandDir(stdin).Times(1)
	mCmdr.EXPECT().SigtermReceived().Return(true).Times(1)

	mAuth := mock_authuser.NewMockAuthorized(ctrl)
	mAuth.EXPECT().BuildsDir().Return("/builds/dir").Times(1)
	mAuth.EXPECT().CacheDir().Return("/cache/dir").Times(1)

	t.Run("verify no alterations made by basic implementation of runner interface", func(t *testing.T) {
		r := NewMechanism(mCmdr, mAuth)

		// We are going to ignore returns and just rely on
		// the expectations of the MockCommander.
		r.JobScriptOutput(script, stdin)
		r.JobScriptReturn(script, stdin)
		r.PipeOutput(stdin)
		r.ReturnOutput(stdin)
		r.CommandDir(stdin)
		r.SigtermReceived()
		assert.Equal(t, "/builds/dir", r.BuildsDir())
		assert.Equal(t, "/cache/dir", r.CacheDir())
	})
}

func Test_mechanism_TransferScript(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	m := mock_command.NewMockCommander(ctrl)
	m.EXPECT().AppendEnv([]string{"JACAMAR_SCRIPT_CONTENTS_0=IyEvdXNyL2Jpbi9lbnYgYmFzaAoKc2V0IC1lbyBwaXBlZmFpbApzZXQgK28gbm9jbG9iYmVyCjogfCBldmFsICQnZWNobyAiUnVubmluZyBqb2Igc2NyaXB0Li4uIlxuJwpleGl0IDAK"}).Times(1)

	tests := map[string]basicTests{
		"bad file path (src) provided": {
			src:  "/not/a/valid/file.bash",
			dest: "prepare_script",
			dir:  "/var/tmp",
			assertError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "open /not/a/valid/file.bash: no such file or directory")
			},
		},
		"basic prepare_script provided and transferred to environment": {
			src:  "../../../test/testdata/jobscript.bash",
			dest: "prepare_script",
			dir:  "/var/tmp",
			cmdr: m,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			m := mechanism{
				cmdr: tt.cmdr,
			}
			err := m.TransferScript(tt.src, tt.dest, tt.dir, 1000)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}
