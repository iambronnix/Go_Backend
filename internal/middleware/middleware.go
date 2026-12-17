package middleware

import (
	"backend/internal/table/create"
	"backend/internal/table/delete"
	"backend/internal/table/drop"
	crtusr "backend/internal/user/create"
	dltusr "backend/internal/user/delete"
	rtvusr "backend/internal/user/retrieve"
	uptusr "backend/internal/user/update"
	rtvUsrs "backend/internal/users/retrieve"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"log"
	"math/big"
	"net/http"
	"os"
	"time"
)
func Authenticate(next http.HandlerFunc)http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		//simulate authentication
		isAuthenticated := true
		if !isAuthenticated {
			http.Error(w, "Unauthorised", http.StatusBadRequest)
			return 
		}

		next.ServeHTTP(w,r)
	}
}

func Authorize(role string, next http.HandlerFunc)http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		//simulate authorization based on role
		isAuthorised := role == "admin"
		if !isAuthorised {
			http.Error(w, "forbidden", http.StatusForbidden)
			return 
		}
		next.ServeHTTP(w,r)
	}
}

//first tries to load the ssl cert and key files from the disk,
// f they don't exist, it calls the generateCertificate() to generate a new self-signed certificate and save to the disk
func LoadCertificate() tls.Certificate{
	cert, err := tls.LoadX509KeyPair("server.crt","server.key")
	if err != nil{
		
		if cert, err = generateCertficate(); err != nil{
			log.Fatal(err)
		}
	
		
	}
	return cert
}

func generateCertficate()(tls.Certificate, error){
	//Generate a new self-signed certificate
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "localhost",
		},
		NotBefore: time.Now(),
		NotAfter: time.Now().Add(365*24*time.Hour),
		KeyUsage: x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{
			x509.ExtKeyUsageServerAuth,
		},
	}

	priv, err := rsa.GenerateKey(rand.Reader,2048)
	if err != nil{
		return tls.Certificate{},err
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, &template,&template,&priv.PublicKey,priv)
	if err != nil{
		return tls.Certificate{},err
	}

	cert := tls.Certificate{
		Certificate: [][]byte{derBytes},
		PrivateKey: priv,
	}

	//Save the new certificate into disk

	err = os.WriteFile("server.crt", cert.Certificate[0],0644)
	if err != nil{
		return tls.Certificate{}, err
	}

	if err = os.WriteFile("server.key", x509.MarshalPKCS1PrivateKey(priv),0600);err != nil{
		return tls.Certificate{}, err
	}

	return tls.Certificate{}, err

}



func GetUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/users":
			//handle endpoint 1
			rtvUsrs.Handler().ServeHTTP(w,r)		       
									
			//handle endpoint 2	   
			case "/user/userId":
	        rtvusr.Handler().ServeHTTP(w,r)		
			
			//default handler			
			default:
			http.Error(w,"invalid Request",http.StatusBadRequest)
			return 
		}
	})
}

func PostUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			case "/user":
			crtusr.Handler().ServeHTTP(w,r)		  

		   //handle endpoint2
			case "/table/create":
            create.Handler().ServeHTTP(w,r)		
				
			//handle endpoint 3
			case "/table/delete":
			delete.Handler().ServeHTTP(w,r)
              

		    //handle endpoint 4
			case "/table/drop":	
	        drop.Handler().ServeHTTP(w,r)			

			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}

func PutUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//handle endpoint 1
			case "/user":
		    uptusr.Handler().ServeHTTP(w,r)
			
			//handle endpoint 2
			case "/endpoint2":			
			w.Write([]byte("/endpoint2"))

			//handle endpoint 3
			case "/endpoint3":
			w.Write([]byte("/endpoint3"))

			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return
		}
	})
}

func DeleteUrlInspector()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//handle endpoint 1
			case "/user":
		   dltusr.Handler().ServeHTTP(w,r)
					
			//handle endpoint 2
			case "/endpoint2":
			w.Write([]byte("/endpoint2"))
			
			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}