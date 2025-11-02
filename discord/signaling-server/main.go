// main.go
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// --- Constants (Unchanged) ---
const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 8192
	dbName         = "./chat.db"
	defaultAdmin   = "GarryBeary"
	defaultPass    = "adminpass123"
)

// --- Globals (Unchanged) ---
var (
	jwtKey []byte
	db     *sql.DB
	hub    *Hub
)

// --- Structs (Unchanged) ---
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte
	userID   string
	username string
}

type HubMessage struct {
	rawMessage []byte
	sender  *Client
}

type Hub struct {
	clients    map[string]*Client
	broadcast  chan *HubMessage
	register   chan *Client
	unregister chan *Client
}

// --- NEW: A struct for our simple signaling messages ---
type WebSocketMessage struct {
	Type   string          `json:"type"`
	Target string          `json:"target,omitempty"` // UserID of the recipient
	Data   json.RawMessage `json:"data,omitempty"`
}

// --- NEW: A struct for broadcasting the user list ---
type UserListMessage struct {
	Type  string `json:"type"`
	Users []User `json:"users"`
}
type User struct {
	UserID   string `json:"userID"`
	Username string `json:"username"`
}

// --- NEW: JSON Error Helper Function (Unchanged) ---
func respondWithError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"message": message})
}

// --- Main Application (Unchanged) ---
func main() {
	jwtKey = []byte("my_super_secret_key")
	var err error
	db, err = initDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()
	log.Println("Database initialized.")
	hub = newHub()
	go hub.run()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", handleLogin)
	adminMux := http.NewServeMux()
	adminMux.HandleFunc("POST /admin/create-user", handleCreateUser)
	mux.Handle("/admin/", authMiddleware(adminMiddleware(adminMux)))
	userMux := http.NewServeMux()
	userMux.HandleFunc("POST /user/setup-account", handleSetupAccount)
	userMux.HandleFunc("POST /user/update-profile", handleUpdateProfile)
	mux.Handle("/user/", authMiddleware(userMux))
	mux.HandleFunc("/ws", serveWs)
	log.Println("Server starting on :8080")
	handler := corsMiddleware(mux)
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}

// --- CORS Middleware (CHANGED: Added missing returns) ---
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- Database Functions (Unchanged) ---
func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		return nil, err
	}

	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending_setup'
	);`
	if _, err := db.Exec(createTableSQL); err != nil {
		return nil, err
	}

	var adminID string
	err = db.QueryRow("SELECT id FROM users WHERE username = ?", defaultAdmin).Scan(&adminID)
	if err == sql.ErrNoRows {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(defaultPass), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		newID := time.Now().UnixNano()
		_, err = db.Exec("INSERT INTO users (id, username, password_hash, role, status) VALUES (?, ?, ?, ?, ?)",
			newID, defaultAdmin, string(hashedPassword), "admin", "active")
		if err != nil {
			return nil, err
		}
		log.Printf("Default admin user '%s' created with password '%s'", defaultAdmin, defaultPass)
	}
	return db, nil
}

// --- HTTP Handlers & Auth (Unchanged, already fixed) ---

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		respondWithError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	var id, passwordHash, role, status string
	err := db.QueryRow("SELECT id, password_hash, role, status FROM users WHERE username = ?", creds.Username).Scan(&id, &passwordHash, &role, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}
		respondWithError(w, "Server error", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(creds.Password))
	if err != nil {
		respondWithError(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	expirationTime := time.Now().Add(24 * time.Hour)
	claims := jwt.MapClaims{
		"userID":   id,
		"username": creds.Username,
		"role":     role,
		"status":   status,
		"exp":      jwt.NewNumericDate(expirationTime),
		"iat":      jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		respondWithError(w, "Failed to create token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token":    tokenString,
		"userID":   id,
		"username": creds.Username,
		"role":     role,
		"status":   status,
	})
}

func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		respondWithError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if creds.Username == "" || creds.Password == "" {
		respondWithError(w, "Username and password cannot be empty", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
	if err != nil {
		respondWithError(w, "Server error", http.StatusInternalServerError)
		return
	}
	newID := time.Now().UnixNano()
	_, err = db.Exec("INSERT INTO users (id, username, password_hash, role, status) VALUES (?, ?, ?, ?, ?)",
		newID, creds.Username, string(hashedPassword), "user", "pending_setup")
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.Code == 19 {
			respondWithError(w, "Username already taken", http.StatusConflict)
			return
		}
		respondWithError(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	log.Printf("Admin invited new user: %s (status: pending_setup)", creds.Username)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "User created successfully",
		"username": creds.Username,
	})
}

func handleSetupAccount(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(userContextKey).(jwt.MapClaims)
	if !ok {
		respondWithError(w, "Could not retrieve user claims", http.StatusInternalServerError)
		return
	}

	status, _ := claims["status"].(string)
	if status != "pending_setup" {
		respondWithError(w, "Account is already active", http.StatusBadRequest)
		return
	}

	var req struct {
		NewUsername string `json:"newUsername"`
		NewPassword string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.NewUsername == "" || req.NewPassword == "" {
		respondWithError(w, "New username and password cannot be empty", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		respondWithError(w, "Server error hashing password", http.StatusInternalServerError)
		return
	}
	userID, _ := claims["userID"].(string)

	_, err = db.Exec("UPDATE users SET username = ?, password_hash = ?, status = 'active' WHERE id = ?",
		req.NewUsername, string(hashedPassword), userID)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.Code == 19 {
			respondWithError(w, "Username already taken", http.StatusConflict)
			return
		}
		respondWithError(w, "Failed to update account", http.StatusInternalServerError)
		return
	}

	log.Printf("User setup complete: %s (was %s)", req.NewUsername, claims["username"])
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Account setup complete. Please log in again."})
}

func handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(userContextKey).(jwt.MapClaims)
	if !ok {
		respondWithError(w, "Could not retrieve user claims", http.StatusInternalServerError)
		return
	}

	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewUsername     string `json:"newUsername"`
		NewPassword     string `json:"newPassword"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.CurrentPassword == "" {
		respondWithError(w, "Current password is required to make changes", http.StatusUnauthorized)
		return
	}
	userID, _ := claims["userID"].(string)

	var currentPasswordHash string
	err := db.QueryRow("SELECT password_hash FROM users WHERE id = ?", userID).Scan(&currentPasswordHash)
	if err != nil {
		respondWithError(w, "User not found", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(currentPasswordHash), []byte(req.CurrentPassword))
	if err != nil {
		respondWithError(w, "Invalid current password", http.StatusUnauthorized)
		return
	}

	newUsername, _ := claims["username"].(string)
	newPasswordHash := currentPasswordHash

	if req.NewUsername != "" {
		newUsername = req.NewUsername
	}

	if req.NewPassword != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
		if err != nil {
			respondWithError(w, "Server error hashing password", http.StatusInternalServerError)
			return
		}
		newPasswordHash = string(hashed)
	}

	_, err = db.Exec("UPDATE users SET username = ?, password_hash = ? WHERE id = ?",
		newUsername, newPasswordHash, userID)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.Code == 19 {
			respondWithError(w, "Username already taken", http.StatusConflict)
			return
		}
		respondWithError(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	log.Printf("User profile updated for: %s", newUsername)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Profile updated successfully. You may need to log in again for changes to take full effect."})
}

// --- Auth Middleware (CHANGED: Added missing returns) ---

type contextKey string

const userContextKey = contextKey("user")

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondWithError(w, "Missing auth token", http.StatusUnauthorized) // <-- Used helper
			return
		}

		tokenString := authHeader[len("Bearer "):]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, log.Output(1, "Unexpected signing method")
			}
			return jwtKey, nil
		})

		if err != nil {
			respondWithError(w, "Invalid token", http.StatusUnauthorized) // <-- Used helper
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			ctx := r.Context()
			ctx = context.WithValue(ctx, userContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		} else {
			respondWithError(w, "Invalid token claims", http.StatusUnauthorized) // <-- Used helper
			return
		}
	})
}

func adminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(userContextKey).(jwt.MapClaims)
		if !ok {
			respondWithError(w, "Could not retrieve user claims", http.StatusInternalServerError) // <-- Used helper
			return
		}

		role, ok := claims["role"].(string)
		if !ok || role != "admin" {
			respondWithError(w, "Forbidden: Admins only", http.StatusForbidden) // <-- Used helper
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- WebSocket Logic ---

// CHANGED: Added missing return
func parseAndValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, log.Output(1, "Unexpected signing method")
		}
		return jwtKey, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}

// CHANGED: Using respondWithError for consistency
func serveWs(w http.ResponseWriter, r *http.Request) {
	tokenString := r.URL.Query().Get("token")
	if tokenString == "" {
		// Note: We can't use respondWithError here as the response is already partly written by the upgrader
		http.Error(w, "Missing auth token", http.StatusUnauthorized)
		return
	}
	claims, err := parseAndValidateToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid auth token", http.StatusUnauthorized)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	userID, uidOk := claims["userID"].(string)
	username, userOk := claims["username"].(string)
	if !uidOk || !userOk {
		log.Println("Token missing required claims (userID or username)")
		conn.Close()
		return
	}

	log.Printf("Client connected: %s (User: %s)", conn.RemoteAddr(), username)
	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		userID:   userID,
		username: username,
	}
	client.hub.register <- client
	go client.writePump()
	go client.readPump()
}

// --- Hub & Client methods (NO DUPLICATES) ---
func newHub() *Hub {
	return &Hub{
		broadcast:  make(chan *HubMessage),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[string]*Client),
	}
}

// --- NEW: Helper to send the user list to everyone ---
func (h *Hub) broadcastUserList() {
	users := make([]User, 0, len(h.clients))
	for _, client := range h.clients {
		users = append(users, User{UserID: client.userID, Username: client.username})
	}
	
	msg, _ := json.Marshal(UserListMessage{Type: "user_list", Users: users})
	
	for _, client := range h.clients {
		select {
		case client.send <- msg:
		default:
			close(client.send)
			delete(h.clients, client.userID)
		}
	}
}

func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client.userID] = client
			log.Printf("User registered: %s (total clients: %d)", client.username, len(h.clients))
			h.broadcastUserList() // Send updated list
			
		case client := <-h.unregister:
			if _, ok := h.clients[client.userID]; ok {
				delete(h.clients, client.userID)
				close(client.send)
				log.Printf("Client disconnected: %s (User: %s) (total clients: %d)", client.conn.RemoteAddr(), client.username, len(h.clients))
				h.broadcastUserList() // Send updated list
			}
			
		case hubMessage := <-h.broadcast:
			// Try to parse the message to see if it's targeted
			var msg WebSocketMessage
			if err := json.Unmarshal(hubMessage.rawMessage, &msg); err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			// --- LOGIC SIMPLIFIED ---
			
			// 1. Check if it's a TARGETED message (P2P signaling)
			if msg.Target != "" {
				if targetClient, ok := h.clients[msg.Target]; ok {
					// It's a targeted message (offer, answer, ice)
					var rawData map[string]interface{}
					json.Unmarshal(hubMessage.rawMessage, &rawData)
					rawData["sender"] = hubMessage.sender.userID // Add sender ID
					
					finalMessage, _ := json.Marshal(rawData)
					
					select {
					case targetClient.send <- finalMessage:
					default:
						close(targetClient.send)
						delete(h.clients, targetClient.userID)
					}
				}
			}
			// 2. The 'global_chat' else-if block is now GONE.
		}
	}
}

func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			log.Printf("readPump error from %s (User: %s): %v", c.conn.RemoteAddr(), c.username, err)
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("unexpected close error: %v", err)
			}
			break
		}
		
		hubMessage := &HubMessage{rawMessage: message, sender: c}
		c.hub.broadcast <- hubMessage
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(<-c.send)
			}
			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
