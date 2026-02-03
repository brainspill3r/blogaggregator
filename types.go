package main

import (
	"github.com/bootdotdev/gator/internal/config"
	"github.com/bootdotdev/gator/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}
