package cmd

import (
	"fmt"
	"os"
	"portKiller/internal/port"
	"portKiller/internal/process"
	"portKiller/internal/ui"
	"strconv"
	"strings"
	"time"
)

func Execute() {
	if(len(os.Args) < 2) {
		help()
		os.Exit(1)
	}

	fmt.Println(ui.YELLOW + "Port Killer is running..." + ui.RESET)
	name := "Port Killer"

	for _, arg := range os.Args[1:] {
		portNumber, err := strconv.Atoi(arg)
		if err != nil {
			fmt.Println(ui.RED+"This is not a number: "+ui.RESET, arg)
			continue
		}

		killed := killPort(portNumber, name)
		if killed {
			fmt.Printf(ui.GREEN+"Process on Port %d killed!\n"+ui.RESET, portNumber)
		}
	}
}

func killPort(portNumber int, name string) bool {
	fmt.Printf(ui.YELLOW+"%s is searching on port: %d\n"+ui.RESET, name, portNumber)
	time.Sleep(1 * time.Second)

	pids, err := port.Find(portNumber)
	if err != nil {
		fmt.Printf(ui.RED+"No process running on port %d\n"+ui.RESET, portNumber)
		return false
	}

	lines := strings.Split(pids, "\n")
	for _, pid := range lines {
		fmt.Printf(ui.YELLOW+"Killing PID: %s"+ui.RESET+"\n", pid)
		err = process.Kill(pid)
		if err != nil {
			fmt.Println(ui.RED+"Could not kill process: "+ui.RESET, err)
		}
	}

	return true
}

func help() {
	if len(os.Args) > 1 && os.Args[1] == "--help" {
		fmt.Println(ui.YELLOW + "portKiller - Kill processes running on a port" + ui.RESET)
		fmt.Println()
		fmt.Println("Usage:")
		fmt.Println("  portKiller <port>")
		fmt.Println("  portKiller <port1> <port2> ...")
		fmt.Println()
		fmt.Println("Examples:")
		fmt.Println("  portKiller 8000")
		fmt.Println("  portKiller 8000 3000 5000")
		os.Exit(0)
	}
}
