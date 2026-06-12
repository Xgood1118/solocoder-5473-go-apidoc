package watch

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	watcher          *fsnotify.Watcher
	debounceDuration time.Duration
	eventChan        chan string
	stopChan         chan struct{}
}

func New(dir string) (*Watcher, error) {
	if dir == "" {
		return nil, errors.New("directory path cannot be empty")
	}

	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("path is not a directory")
	}

	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		watcher:          fsWatcher,
		debounceDuration: 500 * time.Millisecond,
		eventChan:        make(chan string),
		stopChan:         make(chan struct{}),
	}

	err = w.addRecursive(dir)
	if err != nil {
		fsWatcher.Close()
		return nil, err
	}

	go w.debounceLoop()

	return w, nil
}

func (w *Watcher) addRecursive(dir string) error {
	return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return w.watcher.Add(path)
		}
		return nil
	})
}

func (w *Watcher) debounceLoop() {
	var (
		timer  *time.Timer
		dirSet = make(map[string]struct{})
	)

	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			if !isGoFile(event.Name) {
				continue
			}
			if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
			dir := filepath.Dir(event.Name)
			dirSet[dir] = struct{}{}

			if timer != nil {
				timer.Stop()
			}
			timer = time.NewTimer(w.debounceDuration)

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			if err != nil {
				continue
			}

		case <-func() <-chan time.Time {
			if timer != nil {
				return timer.C
			}
			return nil
		}():
			dirs := make([]string, 0, len(dirSet))
			for d := range dirSet {
				dirs = append(dirs, d)
			}
			clear(dirSet)
			timer = nil

			for _, d := range dirs {
				select {
				case w.eventChan <- d:
				case <-w.stopChan:
					return
				}
			}

		case <-w.stopChan:
			return
		}
	}
}

func (w *Watcher) Events() <-chan string {
	return w.eventChan
}

func (w *Watcher) Close() error {
	close(w.stopChan)
	return w.watcher.Close()
}

func isGoFile(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".go")
}
