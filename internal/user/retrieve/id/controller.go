package id

import (
	"encoding/json"
	"log"
	"net/http"

)

//retrieve user details
func GET()http.Handler{
  return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
      //create an instance of User{}
      usr := &User{}
      //decode user request
      if err := json.NewDecoder(r.Body).Decode(usr);err!=nil{
        log.Println(err)
        http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
        return 
      }
    
     //persisting to the database     
     err,details := usr.DATABASE()
     if err != nil{
     log.Println(err)
     http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
      return 
     }

     if err := json.NewEncoder(w).Encode(details);err!=nil{
     log.Println(err)
        http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
        return
     }
   log.Println("statusOK")     
   },
   )
	
}