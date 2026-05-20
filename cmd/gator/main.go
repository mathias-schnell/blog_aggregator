package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/mathias-schnell/blog_aggregator/internal/config"
	"github.com/mathias-schnell/blog_aggregator/internal/database"
)

func main() {
	conf, err := config.Read()
	if err != nil {
		fmt.Println("error reading config:", err)
		os.Exit(1)
	}

	db, err := sql.Open("postgres", conf.ConnStr)
	if err != nil {
		fmt.Println("error opening database:", err)
		os.Exit(1)
	}
	defer db.Close()

	s := &state{
		db:     database.New(db),
		config: conf,
	}

	cmds := &commands{
		callbacks: make(map[string]func(*state, command) error),
	}

	cmds.register("agg", handlerAggregate)
	cmds.register("feeds", handlerGetAllFeeds)
	cmds.register("help", handlerHelp)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerGetUsers)
	cmds.register("version", handlerVersion)

	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("browse", middlewareLoggedIn(handlerBrowsePosts))
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerGetCurrentUserFeeds))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("no command provided")
		os.Exit(1)
	}

	cmd := command{
		name: args[0],
		args: args[1:],
	}
	err = cmds.run(s, cmd)
	if err != nil {
		fmt.Println("error running command:", err)
		os.Exit(1)
	}
}
