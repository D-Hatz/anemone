package service

import (
	. "anemone/internal/domain"
	. "anemone/internal/repository"
	. "anemone/internal/uow"
	"context"
)


type UserService struct {
	userRepo *UserRepository
	uow *UnitOfWork
}

func NewUserService(userRepo *UserRepository, uow *UnitOfWork) *UserService {
	return &UserService{userRepo: userRepo, uow: uow}
}

func (s *UserService) GetUserByID(ctx context.Context, ID int) (*User, error) {
	user, err := s.userRepo.GetUserByID(ctx, ID)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}


func (s *UserService) RenameUser(ctx context.Context, ID int, firstName, lastName string) (*User, error) {
	var user *User

	err := s.uow.Do(ctx, func(ctx context.Context, r *RepositoryRegistry) error {
		var err error
		user, err = r.UserRepository().GetUserByID(ctx, ID)

		if err != nil {
			return err
		}

		if user == nil {
			return ErrUserNotFound
		}

		user.Rename(firstName, lastName)
		
		return r.UserRepository().UpdateUser(ctx, user)
	})

	return user, err
}