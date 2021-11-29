package batch

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"gitlab.com/ecp-ci/jacamar-ci/internal/logging"
)

var (
	watchFactory  = watch
	checkInterval = 5 * time.Second
)

func (j Job) TailFiles(
	filenames []string,
	done chan struct{},
	maxWait time.Duration,
	msg logging.Messenger,
) error {
	if maxWait < 0 {
		return fmt.Errorf("invalid time (%v) provided, must be >= 0", maxWait)
	}

	for _, file := range filenames {
		if err := waitFile(file, maxWait); err != nil {
			return fmt.Errorf("unable to locate %s before timeout", file)
		}
	}

	var wg sync.WaitGroup
	wg.Add(len(filenames))
	for _, file := range filenames {
		f := file
		go func() {
			defer wg.Done()
			watchFactory(f, done, msg)
		}()
	}
	wg.Wait()

	return nil
}

// waitFile waits until provided time for a file to exist.
func waitFile(filename string, maxWait time.Duration) error {
	sleep := 10 * time.Second // 10 second, default duration.

	for !fileExists(filename) {
		maxWait = maxWait - time.Duration(sleep)
		if maxWait < 0 {
			return fmt.Errorf("file %s not found", filename)
		}
		time.Sleep(sleep)
	}
	return nil
}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// watch uses the defined watcher library to examine the provided file for any changes and
// print them to standard out.
func watch(filename string, done chan struct{}, msg logging.Messenger) {
	file, err := os.Open(filepath.Clean(filename))
	if err != nil {
		msg.Warn(err.Error())
		return
	}

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer func() {
			wg.Done()
			/* #nosec */
			// file is not written too
			_ = file.Close()
		}()

		finished := false

		for {
			_, err = os.Stat(filename)
			if os.IsNotExist(err) {
				msg.Warn("Error while attempting to watch: %s, file removed", filename)
				return
			} else if errors.Is(err, io.EOF) {
				// End of file reached, obtain final modifications before closing routine.
				finished = true
			}

			select {
			case <-done:
				finished = true
			}

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				text := scanner.Text()
				msg.Stdout(text)
			}

			if finished {
				return
			}

			// Limit check to pre-defined interval.
			time.Sleep(checkInterval)
		}
	}()

	wg.Wait()
}

// CreateFiles takes a list of files (prefer full path) and generates
// and empty file. Errors are printed as warnings.
func CreateFiles(files []string, msg logging.Messenger) {
	for _, file := range files {
		fp, _ := filepath.Abs(file)
		/* #nosec */
		// variable file path required
		f, err := os.OpenFile(fp, os.O_CREATE, 0600)
		if err != nil {
			msg.Warn("Error while attempting to create file (%s): %s", file, err.Error())
			return
		}
		_ = f.Close()
	}
}
