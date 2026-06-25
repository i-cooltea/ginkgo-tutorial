package test3

type Item struct {
	Name  string
	Price float64
}

type Cart struct {
	Items []Item
}

func (c *Cart) AddItem(item Item) {
	c.Items = append(c.Items, item)
}

func (c *Cart) TotalPrice() float64 {
	total := 0.0
	for _, item := range c.Items {
		total += item.Price
	}
	return total
}
