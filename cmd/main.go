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
	userCreationQuery := `
	CREATE TABLE IF NOT EXISTS users(
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	firstName TEXT NOT NULL,
	lastName TEXT NOT NULL,
	email TEXT UNIQUE NOT NULL,
	createdAt timestamptz DEFAULT now()
)


	`

	attendeesCreationQuery := `
	CREATE TABLE IF NOT EXISTS attendees(
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	userID uuid NOT NULL,
	createdAt timestamptz DEFAULT now(),
	updatedAt timestamptz DEFAULT now(),
	CONSTRAINT fk_users FOREIGN KEY (userID) REFERENCES users(id) on DELETE CASCADE
)
	`
	if _, err := conn.Exec(ctx, userCreationQuery); err != nil {
		log.Println(err.Error())
	}
	if _, err := conn.Exec(ctx, attendeesCreationQuery); err != nil {
		log.Println(err.Error())
	}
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
