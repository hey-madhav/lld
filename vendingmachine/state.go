package vendingmachine

type State interface {
	InsertCoin(c Coin)
	SelectProduct(productID string)
	Dispense()
	Refund()
}