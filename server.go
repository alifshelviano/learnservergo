
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
)

// Order represents a single laundry order
type Order struct {
	ID     int    `json:"id"`
	Item   string `json:"item"`
	Status string `json:"status"` // e.g., "pending", "in_progress", "completed"
}

var (
	orders  = make(map[int]Order)
	nextID  = 1
	ordersMutex = &sync.Mutex{}
)

func main() {
	http.HandleFunc("/orders", ordersHandler)
	http.HandleFunc("/orders/", orderHandler)
	fmt.Println("Washing Shop server listening on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()

	switch r.Method {
	case "GET":
		// List all orders
		var orderList []Order
		for _, order := range orders {
			orderList = append(orderList, order)
		}
		json.NewEncoder(w).Encode(orderList)

	case "POST":
		// Create a new order
		var order Order
		if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		order.ID = nextID
		nextID++
		order.Status = "pending"
		orders[order.ID] = order
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(order)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()

	id, err := strconv.Atoi(r.URL.Path[len("/orders/"):])
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order, ok := orders[id]
	if !ok {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	switch r.Method {
	case "GET":
		// Get a single order
		json.NewEncoder(w).Encode(order)

	case "PUT":
		// Update an order's status
		var updatedOrder Order
		if err := json.NewDecoder(r.Body).Decode(&updatedOrder); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		order.Status = updatedOrder.Status
		orders[id] = order
		json.NewEncoder(w).Encode(order)

	case "DELETE":
		// Delete an order
		delete(orders, id)
		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
