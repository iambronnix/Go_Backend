package middleware

import (
	"backend/internal/table/create"
	"backend/internal/table/delete"
	"backend/internal/table/drop"
	crtusr "backend/internal/user/create"
	dltusr "backend/internal/user/delete"
	gtusrs "backend/internal/user/retrieve"
	aptusr "backend/internal/user/update"
	gtusr "backend/internal/user/retrieve/id"
	crtOrd "backend/internal/order/create"
	dltOrd "backend/internal/order/delete"
    gtOrd  "backend/internal/order/retrieve/id"
    gtOrds "backend/internal/order/retrieve"
	aptOrd "backend/internal/order/update"
    crtPy "backend/internal/payments/create"
	dltPy "backend/internal/payments/delete"
	gtPy  "backend/internal/payments/retrieve"
	aptPy "backend/internal/payments/update"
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


//route get requests to handlers
func GET()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//handle endpoint 1
			// retrieve user details
			case "/user/user_id":
            gtusr.GET()		 
									
			//handle endpoint 2	
			// retrieve users   
			case "/users":
			 gtusrs.GET()
           
			//handle endpoint 3
			// retrieve order by id
			case "/order/order_id":
			gtOrd.GET()

			//handle endpoint 4
			// retrieve list of orders
			case "/order":
			gtOrds.GET()

			//handle endpoint 5
			// retrieve payment
			case "/payment/get_payment":
			gtPy.GET()
			
			//default handler			
			default:
			http.Error(w,"invalid Request",http.StatusBadRequest)
			
			return 
		}
	})
}

func POST()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//post user_details
			case "/user/user_details":
          	  crtusr.POST()

		   //handle endpoint2
		   //post table creation request
			case "/table/create_table":
			 create.POST()           	
				
			//handle endpoint 3
			// post table deletion request
			case "/table/delete_table":
			delete.DELETE()              

		    //handle endpoint 4
			//post table drop request
			case "/table/drop_table":	
			drop.DROP()	
			
           //handle endpoint 5
           // post order
            case "/order/order_details":
            crtOrd.POST() 	
           
           //handle endpoint6
           // post payment
           case "/payment/post_payment":
           crtPy.POST()	

			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}

func PUT()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//handle endpoint 1
			// update user details
			case "/user/update_user":
		   aptusr.UPDATE()
			
			//handle endpoint 2
			// update order details
			case "/order/update_order":			
			aptOrd.UPDATE()

			//handle endpoint 3
			// update payment
			case "/payment/update_payment":
			aptPy.UPDATE()			

			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return
		}
	})
}

func DELETE()http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		urlPath := r.URL.Path

		switch urlPath{
			//handle endpoint 1
			// delete user details
			case "/user":
		   dltusr.DELETE()
					
			//handle endpoint 2
			// delete order details
			case "/order/delete_order":
			dltOrd.DELETE()

			//handle endpoint 3
			// delete payment
			case "payment/delete_payment":
			dltPy.DELETE()
			
			//default handler
			default:
			http.Error(w,"Invalid Request",http.StatusBadRequest)
			return 
		}
	})
}