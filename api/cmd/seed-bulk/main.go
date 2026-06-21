package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"user-dashboard/api/internal/platform/config"
	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

const defaultBulkPassword = "password123"

func main() {
	count := flag.Int("count", 1000, "number of bulk users to ensure exist")
	batchSize := flag.Int("batch", 100, "insert batch size")
	emailDomain := flag.String("domain", "example.com", "email domain for bulk users")
	flag.Parse()

	if *count < 1 {
		log.Fatal("count must be at least 1")
	}
	if *batchSize < 1 {
		log.Fatal("batch must be at least 1")
	}

	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}

	if err := db.AutoMigrate(&user.User{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	pattern := fmt.Sprintf("bulk-user-%%@%s", *emailDomain)

	var existing int64
	if err := db.WithContext(ctx).Model(&user.User{}).Where("email LIKE ?", pattern).Count(&existing).Error; err != nil {
		log.Fatalf("count existing bulk users: %v", err)
	}

	if existing >= int64(*count) {
		log.Printf("bulk seed skipped: already have %d users matching %s", existing, pattern)
		return
	}

	passwordHash, err := util.HashPassword(defaultBulkPassword)
	if err != nil {
		log.Fatalf("hash password: %v", err)
	}

	toCreate := *count - int(existing)
	log.Printf("creating %d bulk users (target %d, existing %d)...", toCreate, *count, existing)

	start := time.Now()
	created := 0
	users := make([]user.User, 0, *batchSize)

	for i := 1; i <= *count && created < toCreate; i++ {
		email := fmt.Sprintf("bulk-user-%04d@%s", i, *emailDomain)
		var found int64
		if err := db.WithContext(ctx).Model(&user.User{}).Where("email = ?", email).Count(&found).Error; err != nil {
			log.Fatalf("check email %s: %v", email, err)
		}
		if found > 0 {
			continue
		}

		users = append(users, user.User{
			ID:           uuid.New(),
			Name:         fmt.Sprintf("Bulk User %04d", i),
			Email:        email,
			PasswordHash: passwordHash,
			Role:         user.RoleAdmin,
			Status:       user.StatusActive,
		})
		created++

		if len(users) >= *batchSize {
			if err := db.WithContext(ctx).CreateInBatches(users, *batchSize).Error; err != nil {
				log.Fatalf("batch insert: %v", err)
			}
			log.Printf("inserted %d / %d", created, toCreate)
			users = users[:0]
		}
	}

	if len(users) > 0 {
		if err := db.WithContext(ctx).CreateInBatches(users, *batchSize).Error; err != nil {
			log.Fatalf("batch insert: %v", err)
		}
	}

	elapsed := time.Since(start)
	var total int64
	_ = db.WithContext(ctx).Model(&user.User{}).Where("email LIKE ?", pattern).Count(&total)
	log.Printf("bulk seed completed: created %d users in %s (%d total matching %s)", created, elapsed.Round(time.Millisecond), total, pattern)
	log.Printf("bulk users password: %s", defaultBulkPassword)
}
