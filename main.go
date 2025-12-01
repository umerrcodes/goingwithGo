package main 

import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from your first Go HTTP server!")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "This is the About page!")
}


func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/about", aboutHandler)

	fmt.Println("Starting Server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
			fmt.Println("Error starting server:", err)
	}
}  
