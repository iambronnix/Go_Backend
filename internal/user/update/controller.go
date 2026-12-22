package update

import (
	"encoding/json"
	"log"
	"net/http"
)

//update user details
func UPDATE()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//create an instance of User{}
		//extract user_id
	   // id := r.PathValue("id")
		usr := &User{}
		//decode user request
		if err := json.NewDecoder(r.Body).Decode(usr);err !=nil{
			log.Println(err)
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)			
			return 
		}

		err, result := usr.DATABASE()
		if err != nil{
			log.Println(err)
			http.Error(w,"Internal Server Error",http.StatusInternalServerError)
		   return 
		}
		log.Println(result)
		w.WriteHeader(http.StatusAccepted)
			
	})
}