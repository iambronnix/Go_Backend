package create

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
)

var buf bytes.Buffer

// post order
func POST()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//create an instance of CreateOrder{}
		order := &CreateOrder{}
		//unmarshall orders
		if err := json.NewDecoder(r.Body).Decode(order);err != nil{
           http.Error(w,"Internal Server Error",http.StatusInternalServerError)
          return 			
		}
        
		//implement db
		result, err := order.DATABASE()
		if err != nil{
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)
			return 
		}
		//log result and return status 200
		log.Println(result)
		w.WriteHeader(http.StatusOK)

		
	})
}



