package users

import (
	"context"
	"log"

	"github.com/Parachurami/internals/store"
	"github.com/Parachurami/types"
)

type Service interface {
	CreateUser(params *types.CreateUserParams) (*types.User, error)
	VerifyUser(params *types.VerifyUserParams) (*types.User, error)
	GetVerifiedUsers() ([]types.User, error)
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

func (s *svc) VerifyUser(params *types.VerifyUserParams) (*types.User, error) {
	ctx := context.Background()
	user, err := s.store.VerifyUser(ctx, params)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *svc) GetVerifiedUsers() ([]types.User, error) {
	ctx := context.Background()
	users, err := s.store.GetVerifiedUsers(ctx)
	return users, err
}
