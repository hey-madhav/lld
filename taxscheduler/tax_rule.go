package taxscheduler

type TaxRule interface {
	Calculate(amount float64) float64
}

type FlatTax struct {
	Rate float64
}

func (f *FlatTax) Calculate(amount float64) float64 {
	return amount * f.Rate
}