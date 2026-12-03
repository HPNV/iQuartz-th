package delivery

import "stockflow/backend/service"

type IDelivery interface {
	Product() IProductHandler
	Order() IOrderHandler
}

type Delivery struct {
	product IProductHandler
	order   IOrderHandler
}

func NewDelivery(svc service.IRegistry) *Delivery {
	return &Delivery{
		product: NewProductHandler(svc.Product()),
		order:   NewOrderHandler(svc.Order()),
	}
}

func (d *Delivery) Product() IProductHandler {
	return d.product
}

func (d *Delivery) Order() IOrderHandler {
	return d.order
}
