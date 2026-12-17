package retrieve

import (
	"net/http"

)




//https://youtube.com/shorts/H6ZSazXVY2M
//https://www.youtube.com/watch?v=RQmqcaS5LIM
//retrive general lists of orders
func RetrieveOrdersHandler()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		
	
		
	})
}

//retrieve order by ID
func RetrieveOrderHandler()http.Handler{
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//handle retrieve order by id here
		// persist the database herepay
	
		
	})
}



