package cmd

import (
	"fmt"
	"os"
	"strconv"
	"portKiller/internal/port"

)

func Execute() {
	fmt.Println("Port Killer is running...")
	name := "Port Killer"

	if(len(os.Args) <= 1) {
		fmt.Println("Please enter a Port: portKiller 3000")
		os.Exit(1)
	}

	portNumber, error := strconv.Atoi(os.Args[1])
	if(error != nil) {
		fmt.Println("This is not a number: ",os.Args[1]);
		os.Exit(2);
	}
	
	fmt.Printf("%s is searching on port: %d\n",name,portNumber)
	pids, error := port.Find(portNumber)

	if error != nil {
		fmt.Printf("No process running on port %d\n", portNumber)
		os.Exit(0)
	}
	fmt.Printf("PID(s) on port %d: %s\n",portNumber,pids)
}