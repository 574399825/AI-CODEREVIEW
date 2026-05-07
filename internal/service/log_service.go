package service

import (
	"encoding/json"

	"github.com/ai-codereview/pro/internal/domain"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/pkg/logger"
)

type LogService struct {
	logRepo *repository.LogRepo
}

func NewLogService(logRepo *repository.LogRepo) *LogService {
	svc := &LogService{logRepo: logRepo}
	svc.registerHook()
	return svc
}

// registerHook wires the Zap logger to write WARN+ logs into the DB.
func (s *LogService) registerHook() {
	logger.DBLogHook = func(level, module, message, context string) {
		log := &domain.Log{
			Level:   level,
			Module:  module,
			Message: message,
		}
		if context != "" {
			var m map[string]interface{}
			if err := json.Unmarshal([]byte(context), &m); err == nil {
				log.Context = domain.JSONMap(m)
			}
		}
		_ = s.logRepo.Create(log)
	}
}

func (s *LogService) List(q repository.LogListQuery) ([]domain.Log, int64, error) {
	return s.logRepo.List(q)
}
