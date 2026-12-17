package create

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

type CreateOrder struct{
	order []OrderItem
}

//add new order into the db
func (ord *CreateOrder)InsertOrder()(sql.Result,error){
	
}

