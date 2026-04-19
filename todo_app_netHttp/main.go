package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/singhprabhash/handler"
	"github.com/singhprabhash/helpers"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/todos", handler.TodosHandler)
	mux.HandleFunc("/todos/", handler.TodoHandler)

	mux.Handle("/", http.FileServer(http.Dir("./static")))

	handler := helpers.LogMiddleware(helpers.CorsMiddleware(mux))

	addr := ":8080"
	fmt.Println("╔══════════════════════════════╗")
	fmt.Println("║  Todo API running on :8080   ║")
	fmt.Println("╚══════════════════════════════╝")
	fmt.Println("  GET    http://localhost:8080/todos")
	fmt.Println("  POST   http://localhost:8080/todos")
	fmt.Println("  PUT    http://localhost:8080/todos/{id}")
	fmt.Println("  DELETE http://localhost:8080/todos/{id}")
	fmt.Println()

	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal("server error:", err)
	}

}
