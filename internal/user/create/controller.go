package create

import (

	"encoding/json"
	"log"
	"net/http"
	
)

//post user_details ::json 
func POST()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//create an instance of User struct
		usr := &User{}
		//decode into usr instance user request
		if err := json.NewDecoder(r.Body).Decode(usr);err != nil{
			log.Println(err)
			http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
			return 
		}		

		//parse user request struct to database code
		err,result := usr.DATABASE()
		if err != nil{
			log.Println(err)
			http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
			return 
		}

	    log.Println(result)
	    w.WriteHeader(http.StatusAccepted)
		
	},
	)
}