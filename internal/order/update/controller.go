package update

import (
	"net/http"
)

//update order details
func UpdateHandler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//handler all update order logic here
		//persist the db here
	
	})
}