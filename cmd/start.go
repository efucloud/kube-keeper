package main

import (
	"fmt"
	"github.com/efucloud/kube-keeper/cmd/server"
	"math/rand"
	"os"
	"runtime"
	"time"
)

func main() {
	rand.NewSource(time.Now().UTC().UnixNano())
	if len(os.Getenv("GOMAXPROCS")) == 0 {
		runtime.GOMAXPROCS(runtime.NumCPU())
	}
	command := server.NewRunnerServerCommand()
	command.Flags().SortFlags = true
	if err := command.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
