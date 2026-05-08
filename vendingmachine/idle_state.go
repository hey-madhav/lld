package vendingmachine

import "fmt"

type IdleState struct {
	vm *VendingMachine
}

func (s *IdleState) InsertCoin(c Coin) {
	s.vm.balance += int(c)
	s.vm.currentState = &HasMoneyState{
		vm: s.vm,
	}
}

func (s *IdleState) SelectProduct(string) {
	fmt.Println("Insert money first")
}

func (s *IdleState) Dispense() {}

func (s *IdleState) Refund() {}
