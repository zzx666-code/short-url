package main

import (
	"bufio"
	"database/sql"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"crypto/md5"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	dsn := flag.String("dsn", "root:123456@tcp(127.0.0.1:3306)/gozero?parseTime=true", "MySQL DSN")
	count := flag.Int("count", 100000, "number of records to seed")
	mode := flag.String("mode", "seed", "seed | genurls | cleanup")
	flag.Parse()

	db, err := sql.Open("mysql", *dsn)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer db.Close()

	switch *mode {
	case "seed":
		seedData(db, *count)
		genURLs(db, *count)
	case "genurls":
		genURLs(db, *count)
	case "cleanup":
		cleanup(db)
	default:
		log.Fatalf("unknown mode: %s", *mode)
	}
}

func seedData(db *sql.DB, count int) {
	fmt.Printf("Seeding %d records...\n", count)
	start := time.Now()

	batchSize := 1000
	for i := 0; i < count; i++ {
		shortCode := fmt.Sprintf("s%06d", i)
		longURL := fmt.Sprintf("https://example.com/page/%d", i)
		md5sum := fmt.Sprintf("%x", md5.Sum([]byte(longURL)))

		_, err := db.Exec(`INSERT INTO short_url_map (create_by, is_del, status, lurl, md5, surl, expire_at, disabled_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			"bench", 0, 1, longURL, md5sum, shortCode, nil, nil)
		if err != nil {
			log.Fatalf("insert at i=%d: %v", i, err)
		}
		if (i+1)%batchSize == 0 {
			fmt.Printf("  %d / %d\n", i+1, count)
		}
	}
	fmt.Printf("Seeded %d records in %v\n", count, time.Since(start))
}

func genURLs(db *sql.DB, count int) {
	fmt.Println("Generating URL lists...")

	rows, err := db.Query("SELECT surl FROM short_url_map WHERE create_by='bench'")
	if err != nil {
		log.Fatalf("query surl: %v", err)
	}
	defer rows.Close()

	var validCodes []string
	for rows.Next() {
		var surl string
		if err := rows.Scan(&surl); err != nil {
			log.Fatalf("scan: %v", err)
		}
		validCodes = append(validCodes, surl)
	}

	validFile, err := os.Create("benchmark/seed/valid_urls.txt")
	if err != nil {
		log.Fatalf("create valid_urls.txt: %v", err)
	}
	defer validFile.Close()
	validWriter := bufio.NewWriter(validFile)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < count; i++ {
		code := validCodes[rng.Intn(len(validCodes))]
		validWriter.WriteString(code + "\n")
	}
	validWriter.Flush()
	fmt.Printf("Wrote %d valid URLs\n", count)

	invalidFile, err := os.Create("benchmark/seed/invalid_urls.txt")
	if err != nil {
		log.Fatalf("create invalid_urls.txt: %v", err)
	}
	defer invalidFile.Close()
	invalidWriter := bufio.NewWriter(invalidFile)

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	for i := 0; i < count; i++ {
		length := 8 + rng.Intn(3)
		code := make([]byte, length)
		for j := range code {
			code[j] = charset[rng.Intn(len(charset))]
		}
		invalidWriter.WriteString(string(code) + "\n")
	}
	invalidWriter.Flush()
	fmt.Printf("Wrote %d invalid URLs\n", count)
}

func cleanup(db *sql.DB) {
	result, err := db.Exec("DELETE FROM short_url_map WHERE create_by='bench'")
	if err != nil {
		log.Fatalf("cleanup: %v", err)
	}
	affected, _ := result.RowsAffected()
	fmt.Printf("Deleted %d rows\n", affected)
}
