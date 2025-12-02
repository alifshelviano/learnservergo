package main

import (
	"encoding/json"
	"fmt"
	"html/template"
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
	orders      = make(map[int]Order)
	nextID      = 1
	ordersMutex = &sync.Mutex{}
	tmpl        *template.Template
)

func main() {
	// Parse HTML template
	var err error
	tmpl, err = template.New("index").Parse(htmlTemplate)
	if err != nil {
		log.Fatal("Template parsing error:", err)
	}

	// Setup routes
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/orders", ordersHandler)
	http.HandleFunc("/orders/", orderHandler)
	http.HandleFunc("/api/orders", apiOrdersHandler)
	http.HandleFunc("/api/orders/", apiOrderHandler)
	
	fmt.Println("🌐 Washing Shop server listening on port 8080")
	fmt.Println("👉 Buka browser dan klik link: http://localhost:8080")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	ordersMutex.Lock()
	defer ordersMutex.Unlock()
	
	data := struct {
		Orders map[int]Order
	}{
		Orders: orders,
	}
	
	tmpl.Execute(w, data)
}

func apiOrdersHandler(w http.ResponseWriter, r *http.Request) {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()
	
	w.Header().Set("Content-Type", "application/json")
	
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

func apiOrderHandler(w http.ResponseWriter, r *http.Request) {
	ordersMutex.Lock()
	defer ordersMutex.Unlock()
	
	w.Header().Set("Content-Type", "application/json")
	
	id, err := strconv.Atoi(r.URL.Path[len("/api/orders/"):])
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

// Handler untuk kompatibilitas (original endpoints)
func ordersHandler(w http.ResponseWriter, r *http.Request) {
	apiOrdersHandler(w, r)
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	apiOrderHandler(w, r)
}

// HTML Template
const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>Washing Shop Management</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            margin: 20px;
            background-color: #f5f5f5;
        }
        .container {
            max-width: 800px;
            margin: 0 auto;
            background: white;
            padding: 20px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 {
            color: #333;
            text-align: center;
        }
        .controls {
            background: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
        .form-group {
            margin-bottom: 10px;
        }
        input, select {
            padding: 8px;
            margin-right: 10px;
            border: 1px solid #ddd;
            border-radius: 4px;
        }
        button {
            padding: 8px 15px;
            background: #007bff;
            color: white;
            border: none;
            border-radius: 4px;
            cursor: pointer;
        }
        button:hover {
            background: #0056b3;
        }
        button.delete {
            background: #dc3545;
        }
        button.delete:hover {
            background: #c82333;
        }
        .order-card {
            border: 1px solid #ddd;
            padding: 15px;
            margin-bottom: 10px;
            border-radius: 5px;
            background: white;
        }
        .order-id {
            font-weight: bold;
            color: #007bff;
        }
        .status {
            display: inline-block;
            padding: 3px 8px;
            border-radius: 3px;
            font-size: 12px;
            font-weight: bold;
        }
        .status.pending {
            background: #ffc107;
            color: #333;
        }
        .status.in_progress {
            background: #17a2b8;
            color: white;
        }
        .status.completed {
            background: #28a745;
            color: white;
        }
        .instructions {
            background: #e7f3ff;
            padding: 15px;
            border-radius: 5px;
            margin-top: 20px;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🧺 Washing Shop Management</h1>
        
        <div class="instructions">
            <h3>📖 Instruksi:</h3>
            <ol>
                <li>Klik <b>Start Server</b> di terminal dengan: <code>go run main.go</code></li>
                <li>Buka browser dan kunjungi: <a href="http://localhost:8080" target="_blank">http://localhost:8080</a></li>
                <li>Gunakan form di bawah untuk mengelola order laundry</li>
            </ol>
        </div>
        
        <div class="controls">
            <h3>➕ Tambah Order Baru</h3>
            <div class="form-group">
                <input type="text" id="itemInput" placeholder="Item laundry (mis: Baju, Celana, Seprei)" style="width: 300px;">
                <button onclick="addOrder()">Tambah Order</button>
            </div>
        </div>

        <div id="ordersList">
            <h3>📋 Daftar Order</h3>
            {{if .Orders}}
                {{range $id, $order := .Orders}}
                <div class="order-card" id="order-{{$order.ID}}">
                    <div>
                        <span class="order-id">Order #{{$order.ID}}</span>
                        <strong>{{$order.Item}}</strong>
                    </div>
                    <div>
                        Status: 
                        <select id="status-{{$order.ID}}" onchange="updateStatus({{$order.ID}})">
                            <option value="pending" {{if eq $order.Status "pending"}}selected{{end}}>Pending</option>
                            <option value="in_progress" {{if eq $order.Status "in_progress"}}selected{{end}}>In Progress</option>
                            <option value="completed" {{if eq $order.Status "completed"}}selected{{end}}>Completed</option>
                        </select>
                        <button class="delete" onclick="deleteOrder({{$order.ID}})">Hapus</button>
                    </div>
                </div>
                {{end}}
            {{else}}
                <p>Tidak ada order saat ini.</p>
            {{end}}
        </div>
    </div>

    <script>
        async function addOrder() {
            const itemInput = document.getElementById('itemInput');
            const item = itemInput.value.trim();
            
            if (!item) {
                alert('Masukkan item laundry terlebih dahulu!');
                return;
            }
            
            const response = await fetch('/api/orders', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ item: item })
            });
            
            if (response.ok) {
                itemInput.value = '';
                location.reload();
            } else {
                alert('Gagal menambahkan order');
            }
        }
        
        async function updateStatus(orderId) {
            const select = document.getElementById('status-' + orderId);
            const newStatus = select.value;
            
            const response = await fetch('/api/orders/' + orderId, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ status: newStatus })
            });
            
            if (!response.ok) {
                alert('Gagal mengupdate status');
                location.reload();
            }
        }
        
        async function deleteOrder(orderId) {
            if (!confirm('Yakin ingin menghapus order ini?')) {
                return;
            }
            
            const response = await fetch('/api/orders/' + orderId, {
                method: 'DELETE'
            });
            
            if (response.ok) {
                document.getElementById('order-' + orderId).remove();
                location.reload();
            } else {
                alert('Gagal menghapus order');
            }
        }
        
        // Auto-refresh setiap 10 detik
        setInterval(() => {
            fetch('/api/orders')
                .then(response => response.json())
                .then(data => {
                    // Anda bisa implementasi update UI tanpa reload di sini
                });
        }, 10000);
    </script>
</body>
</html>
`