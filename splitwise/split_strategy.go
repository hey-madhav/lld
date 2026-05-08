package splitwise

import "fmt"

type SplitStrategy interface {
	Calculate(amount float64, users []string, input map[string]float64) ([]Split, error)
}

type EqualSplit struct{}

func (e *EqualSplit) Calculate(amount float64, users []string, _ map[string]float64) ([]Split, error) {
	perUser := amount / float64(len(users))

	var splits []Split

	for _, u := range users {
		splits = append(splits, Split{
			UserID: u,
			Amount: perUser,
		})
	}

	return splits, nil
}

type ExactSplit struct{}

func (e *ExactSplit) Calculate(amount float64, users []string, input map[string]float64) ([]Split, error) {
	var total float64

	for _, v := range input {
		total += v
	}

	if total != amount {
		return nil, fmt.Errorf("amount mismatch")
	}

	var splits []Split

	for u, amt := range input {
		splits = append(splits, Split{
			UserID: u,
			Amount: amt,
		})
	}

	return splits, nil
}

func GetSplitStrategy(t SplitType) SplitStrategy {
	switch t {
	case Equal:
		return &EqualSplit{}
	case Exact:
		return &ExactSplit{}
	default:
		return nil
	}
}