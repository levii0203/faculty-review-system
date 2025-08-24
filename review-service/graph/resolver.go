package graph

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.
import (
	"github.com/levii0203/faculty-review/review-service/internal/db"
)

type Resolver struct{
	db *db.DB
}

func NewResolver() *Resolver {
	pg := db.NewPgDB()
	pg.CreateNewClient()
	pg.Ping()
	pg.Initialize()
	return &Resolver{
		db:pg,
	}
}

func (r *Resolver) Close() {
	if r.db !=nil {
		r.db.Close()
	}
}

