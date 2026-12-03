package delivery

import "stockflow/backend/service"

type IDelivery interface {
	Product() IProductHandler
}

type Delivery struct {
	product IProductHandler
}

func NewDelivery(svc service.IRegistry) *Delivery {
	return &Delivery{
		product: NewProductHandler(svc.Product()),
	}
}

func (d *Delivery) Product() IProductHandler {
	return d.product
}
