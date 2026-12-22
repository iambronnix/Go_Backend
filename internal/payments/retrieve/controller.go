package retrieve

import (
	"encoding/json"
	"net/http"
)

//should provide {status} inthe Url
type status struct{
	paid,
	pending,
	cancelled string
}

type Order struct{
	Id string
	Created string
	Status status
}


//retrive payment 
func GET()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//handle payments here
		id := r.PathValue("id")

		response := &Order{}
		err := json.NewEncoder(w).Encode(response)
		if err != nil{
			http.Error(w,"internal server error",http.StatusInternalServerError)
			return 
		}
	})
}