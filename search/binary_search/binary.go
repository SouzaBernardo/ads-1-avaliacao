package binary_search

import (
	"github.com/SouzaBernardo/ads-1-avaliacao/data"
	"github.com/SouzaBernardo/ads-1-avaliacao/search"
)

func Search(users []data.User, targetID string) *data.User {
	low, high := 0, len(users)-1

	for low <= high {
		search.Sleep() 
		mid := low + (high-low)/2
		if users[mid].ID == targetID {
			return &users[mid]
		} else if users[mid].ID < targetID {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return nil
}

type BinarySearch struct{}

func NewBinarySearch() *BinarySearch {
	return &BinarySearch{}
}

func (bs *BinarySearch) Search(users []data.User, targetID string) *data.User {
	return Search(users, targetID)
}