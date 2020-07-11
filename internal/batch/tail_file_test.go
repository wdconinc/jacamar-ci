package batch

import (
	"io/ioutil"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
	"gitlab.com/ecp-ci/jacamar-ci/internal/mocks/mock_logging"
)

const (
	twoSec    = 2 * time.Second
	tenSec    = 10 * time.Second
	twelveSec = 12 * time.Second
)

type tailTests struct {
	file      string
	maxwait   time.Duration
	filenames []string
	msg       logging.Messenger

	done         chan struct{}
	manageFile   func(string)
	closeChannel bool

	assertError      func(*testing.T, error)
	mockWatchFactory func(string, chan struct{}, logging.Messenger)
}

func Test_TailFiles(t *testing.T) {
	f, _ := ioutil.TempFile("/tmp", "tailfiles")
	defer os.Remove(f.Name())

	tests := map[string]tailTests{
		"no filenames provided": {
			filenames: []string{},
			done:      make(chan struct{}),
			maxwait:   tenSec,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err, "no filenames should not results in any error")
			},
		},
		"valid + invalid filename provided": {
			filenames: []string{f.Name(), "/random/file/123.txt"},
			done:      make(chan struct{}),
			maxwait:   tenSec,
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "unable to locate /random/file/123.txt before timeout")
			},
		},
		"invalid time duration (maxtime) provided": {
			filenames: []string{},
			done:      make(chan struct{}),
			maxwait:   -1,
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "invalid maxwait time (-1ns) provided, must be >= 0")
			},
		},
		"no maxtime configured + invlid filename": {
			filenames: []string{"/random/file/123.txt"},
			done:      make(chan struct{}),
			maxwait:   0,
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "unable to locate /random/file/123.txt before timeout")
			},
		},
		"invoke empty watchFactory": {
			filenames: []string{f.Name()},
			done:      make(chan struct{}),
			maxwait:   0,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
			mockWatchFactory: func(file string, done chan struct{}, msg logging.Messenger) {
				return
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			defer close(tt.done)
			if tt.mockWatchFactory != nil {
				watchFactory = tt.mockWatchFactory
			}

			j := Job{}
			err := j.TailFiles(tt.filenames, tt.done, tt.maxwait, logging.NewMessenger())

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_waitFile(t *testing.T) {
	f, _ := ioutil.TempFile("/tmp", "waitfile")
	defer os.Remove(f.Name())

	tests := map[string]tailTests{
		"unable to find file + valid max wait time": {
			file:    "/random/file/123.txt",
			maxwait: twelveSec, // 12s
			assertError: func(t *testing.T, err error) {
				assert.Equal(t, err.Error(), "file /random/file/123.txt not found")
			},
		},
		"unable to find file + no max wait time": {
			file:    "/random/file/123.txt",
			maxwait: 0,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
		"test file exists + valid max timeout": {
			file:    f.Name(),
			maxwait: twelveSec,
			assertError: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		"no test file declared": {
			file:    "",
			maxwait: twelveSec,
			assertError: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := waitFile(tt.file, tt.maxwait)

			if tt.assertError != nil {
				tt.assertError(t, err)
			}
		})
	}
}

func Test_watch(t *testing.T) {
	f1, _ := ioutil.TempFile(os.TempDir(), "watch")
	defer os.Remove(f1.Name())

	f2, _ := ioutil.TempFile(os.TempDir(), "watch")
	defer os.Remove(f2.Name())

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	noFile := mock_logging.NewMockMessenger(ctrl)
	noFile.EXPECT().Warn("open /random/file/123.txt: no such file or directory").AnyTimes()
	helloWorld := mock_logging.NewMockMessenger(ctrl)
	helloWorld.EXPECT().Stdout("Hello").Times(1)
	helloWorld.EXPECT().Stdout("World!").Times(1)

	tests := map[string]tailTests{
		"valid file provided and contents written": {
			file: f1.Name(),
			done: make(chan struct{}),
			msg:  helloWorld,
			manageFile: func(filename string) {
				time.Sleep(twoSec)
				f, _ := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 700)
				f.WriteString("Hello\nWorld!\n")
				time.Sleep(twoSec)
			},
		},
		"no filename provided": {
			file: "",
			done: make(chan struct{}),
		},
		"invalid filename provided": {
			file: "/random/file/123.txt",
			done: make(chan struct{}),
			msg:  noFile,
		},
		"valid file provided and removed unexpectedly": {
			file: f2.Name(),
			done: make(chan struct{}),
			// Simulating the w.Error event cannot be done predictably.
			msg: logging.NewMessenger(),
			manageFile: func(filename string) {
				time.Sleep(twoSec)
				os.Remove(filename)
			},
		},
	}

	for name, tt := range tests {
		var wg sync.WaitGroup
		wg.Add(1)

		go func() {
			defer wg.Done()
			if tt.manageFile != nil {
				tt.manageFile(tt.file)
			}
			time.Sleep(twoSec)
			close(tt.done)
		}()

		t.Run(name, func(t *testing.T) {
			watch(tt.file, tt.done, tt.msg)
		})
		wg.Wait()
	}
}
