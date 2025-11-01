package main

import (
	"fmt"
)

func (commandList *commands) run(s *state, command command) error {
	f, isCommand := commandList.commandList[command.name]
	if !isCommand {
		return fmt.Errorf("the command provided doesn't exist: %v", isCommand)
	}
	return f(s, command)
}

func (c *commands) register(name string, f func(*state, command) error) error {
	_, commandExists := c.commandList[name]
	if commandExists {
		return fmt.Errorf("command already exist in the commandList: %v", commandExists)
	} else {
		c.commandList[name] = f
		createdCmd := fmt.Sprintf("A command function for the entry %s has been created!", name)
		fmt.Println(createdCmd)
	}
	return nil
}
