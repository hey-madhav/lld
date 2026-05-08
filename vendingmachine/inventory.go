package vendingmachine

type Inventory struct {
	items map[string]int
}

func (i *Inventory) IsAvailable(productID string) bool {
	return i.items[productID] > 0
}

func (i *Inventory) Deduct(productID string) {
	i.items[productID]--
}