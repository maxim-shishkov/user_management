package api

import "go.uber.org/zap"

type Service struct {
	secretKey string
	isDev     bool
	logger    *zap.Logger
}

func NewService(secretKey string, isDev bool, logger *zap.Logger) *Service {
	return &Service{
		secretKey: secretKey,
		isDev:     isDev,
		logger:    logger,
	}
}
