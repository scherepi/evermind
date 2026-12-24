// Evermind serves as the core for the home infrastructure I'm designing with my roommate for our IoT devices and homelab services.
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/scherepi/evermind/internal/modules/auth"
	"github.com/scherepi/evermind/internal/modules/services"
	"github.com/scherepi/evermind/internal/modules/util" 
)

// Begun 11/22/2026 by guac, with the hopes of building something from scratch.

var startupMessages = [...]string{
	"oh boy, time to serve again",
	"evermind whirring, vibrating, foaming into being",
	"thunder rolls in from unseen mountains",
};

func main() {
	// set up graceful handling for SIGINT and SIGTERM 
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM);
	defer stop();

	// platform check
	if runtime.GOOS == "windows" {
		fmt.Println("Sorry! Evermind is designed for Linux and won't function here.");
		os.Exit(1);
	}

	// print our randomized startup message!
	fmt.Println(startupMessages[rand.Intn(len(startupMessages))]);	
	// double check that we're running as root
	if os.Geteuid() != 0 {
		// we're not running as root!
		fmt.Println("Please make sure you're running evermind as root!\nPromise it won't misuse it, you can check the source code!");
		os.Exit(1);
	}
	var logbuf bytes.Buffer; // set up a buffer for our log
	mainlog := log.New(&logbuf, "evermind:", log.LstdFlags | log.Lshortfile)
	mainlog.Println("evermind alive");

	serviceManager := new ServiceManager()
	serviceManager.assessServices();
	authManager := A

	<-ctx.Done()
	
}