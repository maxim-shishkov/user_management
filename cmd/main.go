package main

import (
	"user_management/application"
	"user_management/server"
)

func main() {
	app, err := application.NewApp()
	if err != nil {
		panic(err)
	}

	if err = server.Run(app); err != nil {
		panic(err)
	}
}
