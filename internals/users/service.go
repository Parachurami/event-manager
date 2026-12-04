package users

import (
	"context"
	"log"

	"github.com/Parachurami/internals/store"
	"github.com/Parachurami/types"
)

type Service interface {
	CreateUser(params *types.CreateUserParams) (*types.User, error)
}

type svc struct {
	store *store.Store
}

func NewService(store *store.Store) Service {
	return &svc{
		store: store,
	}
}

func (s *svc) CreateUser(params *types.CreateUserParams) (*types.User, error) {
	ctx := context.Background()
	user, err := s.store.CreateUser(ctx, params)
	if err != nil {
		log.Printf("Error in user service: %v\n", err.Error())
		return nil, err
	}
	return user, nil
}
