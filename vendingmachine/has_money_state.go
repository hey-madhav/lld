package vendingmachine

import "fmt"

type HasMoneyState struct {
	vm *VendingMachine
}

func (s *HasMoneyState) InsertCoin(c Coin) {
	s.vm.balance += int(c)
}

func (s *HasMoneyState) SelectProduct(productID string) {
	product := s.vm.products[productID]

	if !s.vm.inventory.IsAvailable(productID) {
		fmt.Println("Out of Stock")
		return
	}

	if s.vm.balance < product.Price {
		fmt.Println("Insufficient funds")
		return
	}

	s.vm.currentState = &DispenseState{
		vm:        s.vm,
		productID: productID,
	}
	s.vm.currentState.Dispense()
}

func (s *HasMoneyState) Dispense() {}

func (s *HasMoneyState) Refund() {
	fmt.Println("Refund:", s.vm.balance)
	s.vm.balance = 0
	s.vm.currentState = &IdleState{vm: s.vm}
}
