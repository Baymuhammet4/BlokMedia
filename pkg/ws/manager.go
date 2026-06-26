package ws

import (
	"log"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
)

type Client struct {
	Conn     *websocket.Conn
	UserID   string
	LastPong time.Time
	mu       sync.Mutex
}

type Manager struct {
	clients    map[string]*Client
	mu         sync.RWMutex
	pongWait   time.Duration
	pingPeriod time.Duration
	done       chan struct{}
}

func NewManager() *Manager {
	return &Manager{
		clients:    make(map[string]*Client),
		pongWait:   60 * time.Second,
		pingPeriod: 30 * time.Second,
		done:       make(chan struct{}),
	}
}

// Add müşderini goşýar we ping/pong başlaýar
func (m *Manager) Add(userID string, conn *websocket.Conn) {
	client := &Client{
		Conn:     conn,
		UserID:   userID,
		LastPong: time.Now(),
	}

	// Pong alanymyzda LastPong täzelenýär
	conn.SetPongHandler(func(string) error {
		client.mu.Lock()
		client.LastPong = time.Now()
		client.mu.Unlock()
		return nil
	})

	m.mu.Lock()
	m.clients[userID] = client
	m.mu.Unlock()

	// Ping goroutini başla
	go m.pingClient(client)
}

// Remove müşderini aýyrýar
func (m *Manager) Remove(userID string) {
	m.mu.Lock()
	delete(m.clients, userID)
	m.mu.Unlock()
}

// Send habary iberýär; iberip bilmese aýyrýar
func (m *Manager) Send(receiverID string, message []byte) {
	m.mu.RLock()
	client, ok := m.clients[receiverID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	err := client.Conn.WriteMessage(websocket.TextMessage, message)
	if err != nil {
		log.Printf("WebSocket ýazma ýalňyşlygy: %v", err)
		m.Remove(receiverID)
	}
}

// pingClient belli bir aralykda ping iberýär, pong gelmese baglanyşygy kesýär
func (m *Manager) pingClient(c *Client) {
	ticker := time.NewTicker(m.pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mu.Lock()
			if time.Since(c.LastPong) > m.pongWait {
				c.mu.Unlock()
				c.Conn.Close()
				m.Remove(c.UserID)
				return
			}
			c.mu.Unlock()

			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				m.Remove(c.UserID)
				return
			}
		case <-m.done:
			return
		}
	}
}

// StartCleanup her minutdan öli baglanyşyklary arassalaýar
func (m *Manager) StartCleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.mu.Lock()
			for id, client := range m.clients {
				client.mu.Lock()
				if time.Since(client.LastPong) > m.pongWait {
					client.Conn.Close()
					delete(m.clients, id)
				}
				client.mu.Unlock()
			}
			m.mu.Unlock()
		case <-m.done:
			return
		}
	}
}

func (m *Manager) Stop() {
	close(m.done)
}
