package main

import (
	"context"
	"log"

	"github.com/Parachurami/cmd/api"
	"github.com/Parachurami/config"
	"github.com/Parachurami/internals/db"
	"github.com/Parachurami/utils"
)

func main() {
	ctx := context.Background()
	mailer, err := utils.NewMailer()
	if err != nil {
		log.Println(err.Error())
	}
	conn, conErr := db.InitDB(ctx)
	if conErr != nil {
		log.Println(conErr.Error())
	}
	config := api.NewConfig(config.PORT, config.DB_CONN_STR)
	app := api.NewApplication(conn, config, mailer)
	if appErr := app.Run(app.Mount()); appErr != nil {
		log.Println(appErr.Error())
	}
	defer conn.Close(ctx)
}
