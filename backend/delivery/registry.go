package delivery

import "stockflow/backend/service"

type IDelivery interface {
}

type Delivery struct {
}

func NewDelivery(service service.IRegistry) *Delivery {
	return &Delivery{}
}
