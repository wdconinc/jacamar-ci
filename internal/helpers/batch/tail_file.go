/*
	Add LICENSE details
*/

package batch

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	// TODO (paulbry) review recent changes and switch to fork?
	"github.com/radovskyb/watcher"
	"gitlab.com/ecp-ci/hpc-executor/internal/logger"
)

func TailFiles(filenames []string, done chan bool) error {
	// Check that all files exist before continuing.
	for _, file := range filenames {
		// TODO (paulbry) allow configurable timeout?
		if err := waitFile(file, "2m"); err != nil {
			return fmt.Errorf("unable to locate %s before timeout", file) // no file found
		}
	}

	var wg sync.WaitGroup
	wg.Add(len(filenames))
	for _, file := range filenames {
		f := file
		go func() {
			defer wg.Done()
			watch(f, done)
		}()
	}
	wg.Wait()

	return nil
}

// waitFile waits until provided maxtime for a file to exist.
// Returns error if file is never found.
func waitFile(filename, maxtime string) error {
	sleep, _ := time.ParseDuration("10s")
	mt, _ := time.ParseDuration(maxtime)
	maxWait := time.Duration(mt)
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

// watch uses the defined watcher library to examine the provided file for any
// changes and print them to standard out.
func watch(filename string, done chan bool) {
	w := watcher.New()

	w.SetMaxEvents(1)
	w.FilterOps(watcher.Write)

	file, err := os.Open(filepath.Clean(filename))
	if err != nil {
		logger.Warn(err.Error())
		return
	}
	defer file.Close()

	go func() {
		defer w.Close()
		finished := false

		for {
			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				text := scanner.Text()
				fmt.Println(text)
			}

			if finished {
				return
			}

			_, err := file.Seek(0, os.SEEK_CUR)
			if err != nil {
				return
			}

			select {
			case <-w.Event:
				continue
			case <-w.Error:
				logger.Warn("Error while attempting to watch: %s, output interrupted", filename)
				finished = true
			case <-w.Closed:
				finished = true
			case <-done:
				finished = true
			}
		}
	}()

	if err := w.Add(filename); err != nil {
		logger.Warn(err.Error())
		return
	}

	// Start the watching process - it'll check for changes every 5s.
	// TODO (paulbry) make the time configurable?
	if err := w.Start(time.Second * 5); err != nil {
		logger.Warn(err.Error())
	}
}
