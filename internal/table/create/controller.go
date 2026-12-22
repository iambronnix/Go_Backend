package create

import (
	"log"
	"net/http"
)


func POST()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	    //check if parameter parsed to url is true for table creation
	    if r.PathValue("create") == "true"{
						err,result := DATABASE()
						if err != nil{
					       log.Println(err)
						   http.Error(w,http.StatusText(http.StatusInternalServerError),http.StatusInternalServerError)
					        return 
						}
						log.Println(result)
						w.WriteHeader(http.StatusAccepted)
						return 
			}
		log.Println("Bad Request")
		w.WriteHeader(http.StatusBadRequest)			
	})
}