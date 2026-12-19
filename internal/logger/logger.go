package logger

import "go.uber.org/zap"

func New(env string) (*zap.SugaredLogger, error) {
	var baseLogger *zap.Logger
	var err error

	if env == "production" {
		baseLogger, err = zap.NewProduction(
			zap.AddStacktrace(zap.ErrorLevel),
		)
	} else {
		baseLogger, err = zap.NewDevelopment(
			zap.AddStacktrace(zap.ErrorLevel),
		)
	}

	if err != nil {
		return nil, err
	}

	return baseLogger.Sugar(), nil
}
