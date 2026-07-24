package domain

import "time"

type Loans struct {
	LoanId       string    `json:"branch_id,omitempty" bson:"branch_id"`
	BranchId     string    `json:"branch_name,omitempty" bson:"branch_name"`
	CustomerId string    `json:"branch_location,omitempty" bson:"branch_location"`
	LoanAmount       int64 `json:"create_at,omitempty" bson:"create_at"`
	DateIssued       time.Time `json:"update_at,omitempty" bson:"update_at"`
}
