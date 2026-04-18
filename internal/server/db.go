package server

import (
	"database/sql"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func InitDB(dbPath string) (*DB, error) {
	database, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	createTableSQL := `CREATE TABLE IF NOT EXISTS agents (
		"client_id" TEXT PRIMARY KEY,
		"status" TEXT,
		"last_seen" DATETIME,
		"ip_address" TEXT
	);`

	_, err = database.Exec(createTableSQL)
	if err != nil {
		return nil, err
	}

	return &DB{database}, nil
}

func (db *DB) UpdateAgentStatus(clientID string, status string, ipAddress string) {
	now := time.Now()
	query := `INSERT INTO agents (client_id, status, last_seen, ip_address) 
		VALUES (?, ?, ?, ?) 
		ON CONFLICT(client_id) DO UPDATE SET 
		status=excluded.status, last_seen=excluded.last_seen, ip_address=excluded.ip_address`
	
	_, err := db.Exec(query, clientID, status, now, ipAddress)
	if err != nil {
		log.Printf("Error updating agent DB: %v", err)
	}
}

func (db *DB) MarkAllOffline() {
	query := `UPDATE agents SET status='offline' WHERE status='online'`
	res, err := db.Exec(query)
	if err != nil {
		log.Printf("Error marking all agents offline: %v", err)
		return
	}
	affected, _ := res.RowsAffected()
	if affected > 0 {
		log.Printf("Reset %d stale agents to offline on startup", affected)
	}
}



// LogActiveAgents prints the currently active agents
func (db *DB) LogActiveAgents() {
	rows, err := db.Query(`SELECT client_id, last_seen FROM agents WHERE status='online'`)
	if err != nil {
		log.Printf("Error querying active agents: %v", err)
		return
	}
	defer rows.Close()

	log.Println("=== Active Agents (Live) ===")
	count := 0
	for rows.Next() {
		var id string
		var lastSeen time.Time
		rows.Scan(&id, &lastSeen)
		log.Printf("- Agent: %s (Last seen: %v)", id, lastSeen.Format(time.RFC3339))
		count++
	}
	log.Printf("Total live agents: %d\n============================\n", count)
}
