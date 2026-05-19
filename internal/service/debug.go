package service

  import (
      "context"
      . "anemone/internal/repository"
  )

  type DebugService struct {
      debugRepo *DebugRepository
  }

  func NewDebugService(repo *DebugRepository) *DebugService {
      return &DebugService{debugRepo: repo}
  }

  func (s *DebugService) GetBackendPID(ctx context.Context) (int, error) {
      return s.debugRepo.GetBackendPID(ctx)
  }