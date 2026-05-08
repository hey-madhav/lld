package vendingmachine

import "sync"

type VendingMachine struct {
	inventory    *Inventory
	products     map[string]Product
	currentState State
	balance      int
	mu           sync.Mutex
}
