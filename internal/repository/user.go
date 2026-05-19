package repository

import (
	. "anemone/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	. "anemone/internal/database"
)

type UserRepository struct {
	connection Connection
}


func NewUserRepository(connection Connection) *UserRepository {
	return &UserRepository{connection: connection}
}


func (r *UserRepository) GetUserByID(ctx context.Context, ID int) (*User, error) {
	var user User
	err := r.connection.QueryRow(ctx, "SELECT id, first_name, last_name FROM users WHERE id = $1", ID).Scan(&user.ID, &user.FirstName, &user.LastName)
	
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}


func (r *UserRepository) UpdateUser(ctx context.Context, user *User) error {
	_, err := r.connection.Exec(ctx, "UPDATE users SET first_name = $1, last_name = $2 WHERE id = $3", user.FirstName, user.LastName, user.ID)
	return err
}
