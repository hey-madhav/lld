package vendingmachine

import "fmt"

type DispenseState struct {
	vm        *VendingMachine
	productID string
}

func (s *DispenseState) InsertCoin(Coin) {
	fmt.Println("Wait, dispensing...")
}

func (s *DispenseState) SelectProduct(string) {}

func (s *DispenseState) Dispense() {
	product := s.vm.products[s.productID]

	s.vm.inventory.Deduct(s.productID)
	s.vm.balance -= product.Price

	fmt.Println("Dispensed:", product.Name)

	if s.vm.balance > 0 {
		fmt.Println("Please collect the change:", s.vm.balance)
		s.vm.balance = 0
	}

	s.vm.currentState = &IdleState{vm: s.vm}
}

func (s *DispenseState) Refund() {}
