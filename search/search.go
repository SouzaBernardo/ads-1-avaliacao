package search

import (
	"time"

	"github.com/SouzaBernardo/ads-1-avaliacao/data"
)

type Search interface {
	Search(users []data.User, targetID string) *data.User
}

func Sleep() {
	time.Sleep(10 * time.Millisecond)
}