package update

import "database/sql"

type size struct{
	Small string `json:"small:omitempty"`
	Medium string `json:"medium:omitempty"`
	Big string `json:"big:omitempty"` 
}
type OrderItem struct{
	Product string
	Size size
	Quantity int
}

func (order *OrderItem)UpdateOrder()(sql.Result,error){
	
}