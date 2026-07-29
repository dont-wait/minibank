package domain

import "time"

type Loans struct {
	LoanId     string    `json:"loan_id,omitempty" bson:"loan_id"`
	BranchId   string    `json:"branch_id,omitempty" bson:"branch_id"`
	CustomerId string    `json:"customer_id,omitempty" bson:"customer_id"`
	LoanAmount int64     `json:"loan_amount,omitempty" bson:"loan_amount"`
	DateIssued time.Time `json:"date_issued,omitempty" bson:"date_issued"`
}
