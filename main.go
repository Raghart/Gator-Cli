package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"

	"github.com/Raghart/Gator-Cli/internal/config"
	"github.com/Raghart/Gator-Cli/internal/database"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
	}

	db, err := sql.Open("postgres", "postgres://postgres:postgres@localhost:5432/gator")
	if err != nil {
		log.Fatal(err)
	}

	dbQueries := database.New(db)
	newState := &state{db: dbQueries, cfg: &cfg}

	cmds := commands{commandList: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", handleRegister)
	cmds.register("reset", handleReset)
	cmds.register("users", getUsers)
	cmds.register("agg", handleAgg)
	cmds.register("addfeed", middlewareLoggedIn(handleAddFeed))
	cmds.register("feeds", handleGetFeeds)
	cmds.register("follow", middlewareLoggedIn(handleFollowFeed))
	cmds.register("following", handleFollowing)
	cmds.register("unfollow", middlewareLoggedIn(handleUnfollowFeed))
	cmds.register("browse", middlewareLoggedIn(handleBrowsePosts))

	args := os.Args
	if len(args) < 2 {
		log.Fatal("Usage: cli <command> [args...]")
		os.Exit(0)
	}

	commandName := args[1]
	commandArgs := args[2:]

	err = cmds.run(newState, command{name: commandName, argumments: commandArgs})
	if err != nil {
		log.Fatal(err)
	}
}
