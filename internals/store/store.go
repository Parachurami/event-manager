package store

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/Parachurami/internals/failures"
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
	if id == "" {
		return nil, failures.UserAlreadyExists
	}

	path, err := utils.GenerateQr(id)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	qrPNG, err := utils.QrPNG(id)
	if err != nil {
		log.Print(err)
		return nil, err
	}
	go s.mailer.SendRegistration(params.Email, utils.RegistrationEmail{
		FirstName:    params.FirstName,
		LastName:     params.LastName,
		Email:        params.Email,
		EventName:    "Mimites Movie Screening",
		Date:         "Friday, 18th December, 2026",
		Time:         "4 pm",
		Venue:        "Youth Church Auditorium",
		VenueAddress: "George Avenue by NDDC Road, Off Egbelu-Ogbogoro Road, Rumuolumeni, Port Harcourt",
		EventURL:     "",
		Year:         2026,
		QRCode:       qrPNG,
		MapsURL:      "https://maps.app.goo.gl/c8vVBUhhaVjCwyx46",
	})

	return &types.User{
		ID:        id,
		FirstName: params.FirstName,
		LastName:  params.LastName,
		Email:     params.Email,
		CreatedAt: time.Now(),
		QrCode:    fmt.Sprintf("http://events.juniordev.net/qr/%s", path),
	}, nil
}

func (s *Store) VerifyUser(ctx context.Context, params *types.VerifyUserParams) (*types.User, error) {
	if strings.Trim(params.UserID, " ") == "" || params == nil {
		return nil, errors.New("All fields are required")
	}
	sql, args, err := utils.Builder.Select("*").From("users").Where(squirrel.Eq{"id": params.UserID}).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Query(ctx, sql, args...)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, failures.UserNotFound
		}
		return nil, err
	}
	// defer rows.Close()
	user := new(types.User)

	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email, &user.CreatedAt); err != nil {
			return nil, err
		}
	}
	if user.ID == "" {
		return nil, failures.UserNotFound
	}
	log.Println(*user)
	log.Println(rows)

	getAttendeeQuery, args, err := utils.Builder.Select("*").From("attendees").Where(squirrel.Eq{"userID": user.ID}).ToSql()
	if err != nil {
		return nil, err
	}
	rows, err = s.db.Query(ctx, getAttendeeQuery, args...)
	if err != nil {
		return nil, err
	}
	attendee := new(types.Attendee)
	for rows.Next() {
		if err := rows.Scan(&attendee.ID, &attendee.UserID, &attendee.CreatedAt, &attendee.UpdatedAt); err != nil {
			return nil, err
		}
	}
	if attendee.ID != "" {
		return nil, failures.UserAlreadyVerified
	}
	attendeeQuery, args, err := utils.Builder.Insert("attendees").Columns("userID").Values(params.UserID).ToSql()
	if _, err := s.db.Exec(ctx, attendeeQuery, args...); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Store) GetVerifiedUsers(ctx context.Context) ([]types.User, error) {
	query, args, err := utils.Builder.
		Select("u.id", "u.firstName", "u.lastName", "u.email", "u.createdAt").
		From("users u").
		Join("attendees a ON a.userId = u.id").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	users, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (types.User, error) {
		var u types.User
		err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.CreatedAt)
		return u, err
	})
	return users, err
}
