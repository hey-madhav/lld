package splitwise

import "time"

type User struct {
	ID   string
	Name string
}

type Group struct {
	ID      string
	Name    string
	Members map[string]*User
}

type Expense struct {
	ID        string
	PaidBy    string
	Amount    float64
	Splits    []Split
	GroupID   string
	CreatedAt time.Time
}

type SplitType string

const (
	Equal      SplitType = "equal"
	Exact      SplitType = "exact"
	Percentage SplitType = "percentage"
)

type Split struct {
	UserID string
	Amount float64
}
