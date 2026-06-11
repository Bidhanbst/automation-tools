package database

import (
	"bufio"
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

func loadEnv(filename string) (map[string]string, error) {
	env := make(map[string]string)
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		env[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return env, nil
}

func connectDB() (*sql.DB, error) {
	env, err := loadEnv(".env")
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}

	host := env["DB_HOST"]
	port := env["DB_PORT"]
	user := env["DB_USER"]
	password := env["DB_PASSWORD"]
	dbname := env["DB_NAME"]

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable", host, port, user, password, dbname)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	fmt.Println("Successfully connected to database")
	return db, nil
}

func UpdateServer() {
	db, err := connectDB()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	file, err := os.Open("serverdetails.csv")
	if err != nil {
		log.Fatal("Error opening file", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal("Cannot read CSV:", err)
	}

	for _, row := range records {

		server := Server{
			Hostname: row[0],
			IP:       row[1],
			Username: row[2],
			Password: row[3],
			Port:     row[4],
		}

		err = insertServer(db, server)
		if err != nil {
			log.Println("Insert failed:", err)
			continue
		}

		fmt.Println("Inserted:", server.Hostname)
	}
}

func ListServers() ([]Server, error) {
	db, err := connectDB()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT id, hostname, ipaddress, port, username FROM servers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var servers []Server
	for rows.Next() {
		var s Server
		err = rows.Scan(&s.ID, &s.Hostname, &s.IP, &s.Port, &s.Username)
		if err != nil {
			return nil, err
		}
		fmt.Printf("ID: %d, Hostname: %s, IP: %s, Port: %s, Username: %s\n",
			s.ID, s.Hostname, s.IP, s.Port, s.Username)

		servers = append(servers, s)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return servers, nil
}

func insertServer(db *sql.DB, s Server) error {

	query := `
	INSERT INTO servers (hostname, ipaddress, port, username, password)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (ipaddress) DO NOTHING;
	`

	_, err := db.Exec(query,
		s.Hostname,
		s.IP,
		s.Port,
		s.Username,
		s.Password,
	)

	return err
}

func GetServerByID(id int) (Server, error) {
	var s Server
	db, err1 := connectDB()
	if err1 != nil {
		return s, err1
	}

	query := `SELECT id, hostname, ipaddress, port, username, password 
	          FROM servers WHERE id = $1`

	err := db.QueryRow(query, id).Scan(
		&s.ID,
		&s.Hostname,
		&s.IP,
		&s.Port,
		&s.Username,
		&s.Password,
	)

	return s, err
}
