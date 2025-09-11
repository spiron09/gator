package state

import (
	"github.com/spiron09/gator/internal/config"
	"github.com/spiron09/gator/internal/database"
)

type State struct {
	Cfg *config.Config
	Db *database.Queries
}