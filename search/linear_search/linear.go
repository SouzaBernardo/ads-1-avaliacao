package linear_search

import (
	"github.com/SouzaBernardo/ads-1-avaliacao/data"
	"github.com/SouzaBernardo/ads-1-avaliacao/search"
)

func Search(users []data.User, targetID string) *data.User {
	for _, user := range users {
		search.Sleep() 
		if user.ID == targetID {
			return &user
		}
	}
	return nil
}

type LinearSearch struct{}

func NewLinearSearch() *LinearSearch {
	return &LinearSearch{}
}

func (ls *LinearSearch) Search(users []data.User, targetID string) *data.User {
	return Search(users, targetID)
}