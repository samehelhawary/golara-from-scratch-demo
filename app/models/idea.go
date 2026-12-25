package models

import (
	"github.com/samehelhawary/golara-framework/database/strata"
)

// Idea is a Strata model. Run "golara gen models" after changing
// its fields.
//
//golara:model
type Idea struct {
	strata.IDModel
	UserID      int64  `db:"user_id" fillable:""`
	Description string `db:"description" fillable:""`
	State       string `db:"state" fillable:""`

	User *User `rel:"belongsTo"`
}
