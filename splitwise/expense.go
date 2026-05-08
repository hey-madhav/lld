package splitwise

import "github.com/google/uuid"

type ExpenseService struct {
	balanceSheet *BalanceSheet
}

func (s *ExpenseService) AddExpense(
	paidBy string,
	amount float64,
	users []string,
	splitType SplitType,
	input map[string]float64,
) error {
	strategy := GetSplitStrategy(splitType)
	splits, err := strategy.Calculate(amount, users, input)
	if err != nil {
		return err
	}

	exp := Expense{
		ID:     uuid.New().String(),
		PaidBy: paidBy,
		Amount: amount,
		Splits: splits,
	}

	s.balanceSheet.AddExpense(exp)
	return nil
}