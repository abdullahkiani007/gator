package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/abdullahkiani007/gator/internal/config"
	"github.com/abdullahkiani007/gator/internal/database"

	_ "github.com/lib/pq"
)

type state struct {
	dbQueries *database.Queries
	config    *config.Config
}

func main() {
	// url := os.Getenv("DB_URL")
	data := config.Read()

	// connect with db
	db, err := sql.Open("postgres", data.Db_url)

	if err != nil {
		log.Fatal("error connecting to db")
	}
	dbQueries := database.New(db)

	programState := state{
		dbQueries: dbQueries,
		config:    &data,
	}

	commands := commands{
		CmdMap: make(map[string]func(*state, command) error),
	}
	commands.Register("login", handlerLogin)
	commands.Register("register", register)
	commands.Register("reset", reset)
	commands.Register("users", getUsers)
	commands.Register("agg", handlerAgg)
	commands.Register("addfeed", middlewareLoggedIn(handleAddFeed))
	commands.Register("feeds", handleListFeeds)
	commands.Register("follow", middlewareLoggedIn(handleFeedFollow))
	commands.Register("following", middlewareLoggedIn(handleListFollowingFeeds))
	commands.Register("unfollow", middlewareLoggedIn(handleUnFollowFeed))
	commands.Register("browse", middlewareLoggedIn(handleFetchPosts))
	args := os.Args
	if len(args) < 2 {
		log.Fatal("Invalid number of args")
	}

	command := command{
		Name: args[1],
		Args: args[2:],
	}
	err = commands.Run(&programState, command)
	if err != nil {
		log.Fatalf("%s", err.Error())
	}
	data = config.Read()

}
