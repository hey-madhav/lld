package splitwise

import "sync"

type BalanceSheet struct {
	balances map[string]map[string]float64
	mu       sync.RWMutex
}

func ( b *BalanceSheet) AddExpense(exp Expense) {
	b.mu.Lock()
	defer b.mu.Unlock()

	for _, split := range exp.Splits {
		if split.UserID == exp.PaidBy {
			continue
		}

		owed := split.Amount

		if b.balances[split.UserID] == nil {
			b.balances[split.UserID] = make(map[string]float64)
		}

		b.balances[split.UserID][exp.PaidBy] += owed
	}
}
