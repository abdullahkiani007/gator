package main

import (
	"fmt"
	"log"
	"os"

	"github.com/abdullahkiani007/gator/internal/config"
)

type state struct {
	Config *config.Config
}

func main() {
	data := config.Read()

	programState := state{
		Config: &data,
	}

	commands := commands{
		CmdMap: make(map[string]func(*state, command) error),
	}
	commands.Register("login", handlerLogin)
	args := os.Args
	if len(args) <= 2 {
		log.Fatal("Invalid number of args")
	}
	fmt.Println("argsss", args)

	command := command{
		Name: args[1],
		Args: args[2:],
	}
	commands.Run(&programState, command)
	data = config.Read()

	fmt.Println(data)
}
