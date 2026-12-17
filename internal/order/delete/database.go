package delete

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


//cancel an existing order
func (ordr *OrderItem)CancelOrder()(sql.Result,error){
	
}