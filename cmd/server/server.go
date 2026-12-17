package cli

import (
	mdw "backend/internal/middleware"

	"crypto/tls"

	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"time"
)

var Addr = make(chan string, 1)
type Methods map[string]http.Handler

func(h Methods)ServeHTTP(w http.ResponseWriter, r *http.Request){
	//drain requests body before returning response
	defer func(r io.ReadCloser){
		_,_ = io.Copy(io.Discard, r)
	    _= r.Close()
	}(r.Body)

	if handler, ok := h[r.Method];ok{
		if handler == nil{
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}else{
			handler.ServeHTTP(w,r)
		}
			
		return
	}

   	w.Header().Add("allow", h.allowedMethods())

      if r.Method != http.MethodOptions{
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
}

//return supported methods 
func (h Methods) allowedMethods()string{
	a := make([]string, 0, len(h))

	for k := range h {
		a =append(a, k)
	}
	sort.Strings(a)

	return strings.Join(a,", ")

}
//note that user authentication and authorisation is simulated here
func DefaultHandler() http.Handler{
	return Methods{
		http.MethodGet: mdw.Authenticate(mdw.GetUrlInspector().ServeHTTP),
		http.MethodPost:mdw.Authenticate(mdw.PostUrlInspector().ServeHTTP),
        http.MethodPut:mdw.Authenticate(mdw.Authorize("user",mdw.PutUrlInspector().ServeHTTP)) ,    
        http.MethodDelete:mdw.Authenticate(mdw.Authorize("admin",mdw.DeleteUrlInspector().ServeHTTP)),
	}
}

func Server(){
	
	srv := &http.Server{
		Addr: "localhost:8443",
		Handler: DefaultHandler(),
		ReadHeaderTimeout: time.Minute,
		TLSConfig: &tls.Config{
			Certificates: []tls.Certificate{mdw.LoadCertificate()},
		},
	}
	fmt.Println(srv.Addr)

	l, err := net.Listen("tcp", srv.Addr)
	if err != nil{
		log.Println(err)
		return
	}
	Addr <- srv.Addr
	close(Addr)
	for {
		err := srv.ServeTLS(l,"","")
		if err != nil{
			log.Fatal(err)
		}
 }


}