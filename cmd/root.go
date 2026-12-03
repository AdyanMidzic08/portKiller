package cmd

import (
	"fmt"
	"os"
	"portKiller/internal/ui"
	"portKiller/internal/port"
	"portKiller/internal/process"
	"strconv"
	"time"
)

func Execute() {
	fmt.Println(ui.YELLOW+"Port Killer is running..."+ui.RESET)
	name := "Port Killer"

	if len(os.Args) <= 1 {
		fmt.Println(ui.RED+"Please enter a Port: portKiller 3000"+ui.RESET)
		os.Exit(1)
	}

	portNumber, error := strconv.Atoi(os.Args[1])
	if error != nil {
		fmt.Println(ui.RED+"This is not a number: "+ui.RESET, os.Args[1])
		os.Exit(2)
	}

	fmt.Printf(ui.YELLOW+"%s is searching on port: %d\n"+ui.RESET, name, portNumber)
	time.Sleep(1 * time.Second)

	pids, error := port.Find(portNumber)

	if error != nil {
		fmt.Printf(ui.RED+"No process running on port %d\n"+ui.RESET, portNumber)
		os.Exit(0)
	}

	fmt.Printf(ui.GREEN+"PID(s) on port %d: %s\n"+ui.RESET, portNumber, pids)

	error = process.Kill(pids)
	if error != nil {
		fmt.Println(ui.RED+"Could not kill process: "+ui.RESET, error)
		os.Exit(1)
	}

	fmt.Printf(ui.GREEN+"Process on Port %d killed!\n"+ui.RESET, portNumber)
}
