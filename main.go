package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("server is up")
	http.HandleFunc("/", handleRoot)
	http.HandleFunc("/length/", handleLength)
	http.HandleFunc("/weight/", handleWeight)
	http.HandleFunc("/temparature/", handleTemparature)
	http.HandleFunc("/length/submit/", handleLengthSubmit)
	http.HandleFunc("/weight/submit/", handleWeightSubmit)
	http.HandleFunc("/temparature/submit/", handleTempSubmit)
	http.ListenAndServe(":3000", nil)
}
