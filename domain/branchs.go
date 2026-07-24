package domain

import "time"

type Branch struct {
	BranchId       string    `json:"branch_id,omitempty" bson:"branch_id"`
	BranchName     string    `json:"branch_name,omitempty" bson:"branch_name"`
	BranchLocation string    `json:"branch_location,omitempty" bson:"branch_location"`
	CreateAt       time.Time `json:"create_at,omitempty" bson:"create_at"`
	UpdateAt       time.Time `json:"update_at,omitempty" bson:"update_at"`
}
