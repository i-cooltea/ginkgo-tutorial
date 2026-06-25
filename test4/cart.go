package test4

import "time"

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

// 模拟异步把订单状态改为 "success"
func AsyncCheckout(cart *Cart, status *string) {
	go func() {
		// 模拟网络延迟
		time.Sleep(1000 * time.Millisecond)
		*status = "success"
	}()
}
