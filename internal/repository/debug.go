package repository

import (
	"context"

	. "anemone/internal/database"
)

type DebugRepository struct {
	connection Connection
}

func NewDebugRepository(connection Connection) *DebugRepository {
	return &DebugRepository{connection: connection}
}

func (r *DebugRepository) GetBackendPID(ctx context.Context) (int, error) {
	var pid int
	err := r.connection.QueryRow(ctx, "SELECT pg_sleep(3), pg_backend_pid()").Scan(nil, &pid)
	if err != nil {
		return 0, err
	}
	return pid, nil
}