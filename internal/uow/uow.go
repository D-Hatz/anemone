package uow

import (
	"anemone/internal/repository"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UnitOfWork struct {
	pgxpool *pgxpool.Pool
}


type RepositoryRegistry struct {
	userRepository    *repository.UserRepository
	debugRepository *repository.DebugRepository
}

func (r *RepositoryRegistry) UserRepository() *repository.UserRepository {
	return r.userRepository
}

func (r *RepositoryRegistry) DebugRepository() *repository.DebugRepository {
	return r.debugRepository
}

func New(pgxpool *pgxpool.Pool) *UnitOfWork {
	return &UnitOfWork{pgxpool: pgxpool}
}

func (u *UnitOfWork) Do(ctx context.Context, fn func(ctx context.Context, repository *RepositoryRegistry) error) error {
	tx, err := u.pgxpool.Begin(ctx)
	if err != nil {
		return err
	}
	
	defer tx.Rollback(ctx)

	registry := &RepositoryRegistry{
		userRepository: repository.NewUserRepository(tx),
		debugRepository: repository.NewDebugRepository(tx),
	}

	if err := fn(ctx, registry); err != nil {
		return err
	}

	return tx.Commit(ctx)
}