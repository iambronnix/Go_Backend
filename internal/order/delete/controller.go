package delete

import (
	"encoding/json"
	"net/http"
	"log"
)



func CancelHandler()http.Handler{

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order := &OrderItem{}

		//unmarshall order
        if err := json.NewDecoder(r.Body).Decode(order);err != nil{
        http.Error(w,"Internal Server Error",http.StatusInternalServerError)
        return 
        }
        
   //implement db
   result, err := order.CancelOrder()	 
  if err != nil{
  http.Error(w,"Internal Server Error",http.StatusInternalServerError)
  return 
  } 
//log result and return statusOk 
  log.Println(result)
   w.WriteHeader(http.StatusOK)  
		
	})
}