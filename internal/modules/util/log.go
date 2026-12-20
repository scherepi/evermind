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

const LOG_OPTIONS byte = 0x00000000 // base for log options
const LOG_DATEFILE byte = 0x00000001 // whether or not to hold a separate dayfilre


// uses io.MultiWriter to write logs to multiple destinations - a daily file, a master file, and any configured webhooks.
type LogWriter struct {
	coreWriter io.Writer;
	webhooks []url.URL
}

func logRecover() {
	if r := recover().(error); r != nil {
		switch {
		case errors.Is(r, os.ErrPermission):
			fmt.Println("Failed to create log file due to improper permissions! Please make sure you're running Evermind as root.");
		}
	}
}

func StartLogging(options byte, hooks ...url.URL) (lw *LogWriter) {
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
	
	masterPath := "/var/log/evermind.log";
	
	masterWriter := bufio.NewWriter()
	return &LogWriter{coreWriter: io.MultiWriter()}
}