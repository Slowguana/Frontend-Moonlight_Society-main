package utils

import (
	"os"
	"github.com/rs/zerolog"
)

func SetupLogger(config LogConfig) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.SetGlobalLevel(config.Level)

	if !IsProduction() {
		output := zerolog.ConsoleWriter{Out: os.Stdout, NoColor: false}
		zerolog.New(output).With().Timestamp().Logger()
		return
	}

	zerolog.New(os.Stdout).With().Timestamp().Logger()
}


