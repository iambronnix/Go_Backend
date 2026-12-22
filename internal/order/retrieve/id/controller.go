package id

import "net/http"


//retrieve order by id 
func GET()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//retrieve id param
    id := r.PathValue("id")    
		
	})
}