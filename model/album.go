package model

import (
	"charm.land/bubbles/v2/list"
	"github.com/google/uuid"
)

var _ list.DefaultItem = (*Album)(nil)

type Album struct {
	ID     uuid.UUID
	Artist *Artist
	Name   string
}

func (a *Album) String() string {
	return a.Name
}

func (a *Album) FilterValue() string {
	return a.Name
}

func (a *Album) Title() string {
	return a.Name
}

func (a *Album) Description() string {
	return ""
}
