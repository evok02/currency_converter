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
	http.ListenAndServe(":3000", nil)
}
