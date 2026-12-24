package util
// a custom logging package - logs go to a master log, a daily log, and external dumps if toggled

import (
	"fmt"
	"os"
	"syscall"
	"log"
	"net/url"
	"time"
	"path/filepath"
	"io"
	"bufio"
	"errors"
)

// we've gotta use uint32 instead of byte here, too small
const LOG_OPTIONS uint32 = 		0x00000000 // base for log options
const LOG_DATEFILE uint32 = 	0x00000001 // if this bit is present, the log will keep a separate log for the day
const LOGDBG_HOOKS uint32 = 	0x00000010 // if this bit is present, webhook setup will be disabled
const LOG_JSON uint32 = 		0x00000100 // if this bit is present, all logging will be done in JSON format regardless of hook-specific options
// the logger.
type EvermindHippocampus struct {
	options uint32
	writer LogWriter
	webhooks []url.URL
}

// uses io.MultiWriter to write logs to multiple destinations - a daily file, a master file, and any configured webhooks.
type LogWriter struct {
	multiWriter io.Writer;
	webhooks []url.URL
}

// A Webhooker allows you to customize exactly how Evermind communicates with a webhook.
type Webhooker interface {
	Log() error
}

func logRecover() {
	if r := recover().(error); r != nil {
		switch {
		case errors.Is(r, os.ErrPermission):
			fmt.Println("Failed to create log file due to improper permissions! Please make sure you're running Evermind as root.");
		}
	}
}

func StartLogging(options byte, hooks ...url.URL) (hc *EvermindHippocampus) {
	defer logRecover();
	// master log, at /var/log/evermind.log
	logRoot := "/var/log/evermind";
	// check that the directory exists
	if _, err := os.ReadDir(logRoot); err != nil {
		switch {
		case errors.Is(err, os.ErrNotExist):
			// the directory doesn't exist yet, so first thing we'll do is try to make it
			e := os.Mkdir(logRoot, os.ModeDir);
			if e != nil { panic(e); }
		}
	}
	// read our options byte
	if options & LOG_DATEFILE == LOG_DATEFILE {
		// set up a ticker to automatically shift the dayfile 
		dayTicker := time.NewTicker(time.Hour * 24);
		done := make(chan bool);

		go func() {
			for {
				select {
				case <-done:
					return;
				case <-dayTicker.C:
					shiftDayfile();
				}
			}
		}()
	}
	
	masterWriter := bufio.NewWriter()
	return &LogWriter{coreWriter: io.MultiWriter()}
}

func shiftDayfile() error {
	return nil;
}