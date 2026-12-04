package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Parachurami/types"
	"github.com/Parachurami/utils"
	"github.com/jackc/pgx/v5"
)

type Store struct {
	db     *pgx.Conn
	mailer *utils.Mailer
}

func NewStore(db *pgx.Conn, mailer *utils.Mailer) *Store {
	return &Store{
		db:     db,
		mailer: mailer,
	}
}

func (s *Store) CreateUser(ctx context.Context, params *types.CreateUserParams) (*types.User, error) {
	if params.FirstName == "" || params.LastName == "" || params.Email == "" {
		return nil, errors.New("All fields are required")
	}

	query, args, convErr := utils.Builder.Insert("users").Columns("firstName", "lastName", "email").Values(params.FirstName, params.LastName, params.Email).Suffix("RETURNING id").ToSql()
	if convErr != nil {
		log.Printf("Conversion Error in store: %v\n", convErr.Error())

		return nil, convErr
	}
	rows, executionErr := s.db.Query(ctx, query, args...)
	if executionErr != nil {
		if strings.Contains(executionErr.Error(), "email") {
			log.Println(executionErr)
			return nil, errors.New("User already exists")
		}
		log.Printf("Execution Error in store: %v\n", executionErr.Error())
		log.Printf("SQL: %v\n", query)
		log.Printf("Args: %v\n", args)
		return nil, executionErr
	}
	// 		subject := "You're registered for the Mimites event"

	// 		html := fmt.Sprintf(`
	// <p>Hi %s,</p>
	// <p>Thanks for registering for the Mimites event. Your spot is confirmed.</p>
	// <p><strong>Date:</strong> Saturday, 13 December<br>
	// <strong>Venue:</strong> Main Hall</p>
	// <p>If you didn't sign up, you can ignore this email.</p>
	// <p>See you there,<br>The Mimites team</p>`, params.FirstName)

	// 		text := fmt.Sprintf(
	// 			"Hi %s,\n\nThanks for registering for the Mimites event. Your spot is confirmed.\n\nDate: Saturday, 13 December\nVenue: Main Hall\n\nIf you didn't sign up, you can ignore this email.\n\nSee you there,\nThe Mimites team",
	// 			params.FirstName)
	var id string
	for rows.Next() {
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
	}

	path, err := utils.GenerateQr(id)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	// log.Printf("Qr code: %v\n", string(qrCode))
	go s.mailer.SendRegistration(params.Email, utils.RegistrationEmail{
		FirstName: params.FirstName,
		Email:     params.Email,
		EventName: "Mimites Movie Screening",
		Date:      "18th December, 2026",
		Time:      "12 pm",
		Venue:     "SS15 Youth Church",
		EventURL:  "",
		Year:      2026,
	})

	return &types.User{
		ID:        id,
		FirstName: params.FirstName,
		LastName:  params.LastName,
		Email:     params.Email,
		CreatedAt: time.Now(),
		QrCode:    fmt.Sprintf("http://localhost:8081/%s", path),
	}, nil
}
