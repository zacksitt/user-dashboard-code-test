package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"user-dashboard/api/internal/audit"
	"user-dashboard/api/internal/platform/config"
	"user-dashboard/api/internal/platform/util"
	"user-dashboard/api/internal/user"
)

func main() {
	reset := flag.Bool("reset", false, "truncate users and logs before seeding")
	flag.Parse()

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

	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}
	defer mongoClient.Disconnect(context.Background())

	mongoDB := mongoClient.Database(cfg.MongoDatabase)
	logRepo := audit.NewMongoRepository(mongoDB, cfg.MongoCollection)
	userRepo := user.NewGormRepository(db)

	ctx := context.Background()

	if *reset {
		log.Println("resetting data...")
		if err := userRepo.Truncate(ctx); err != nil {
			log.Fatalf("truncate users: %v", err)
		}
		if err := logRepo.Truncate(ctx); err != nil {
			log.Fatalf("truncate logs: %v", err)
		}
		if err := logRepo.EnsureIndexes(ctx); err != nil {
			log.Fatalf("ensure indexes: %v", err)
		}
	}

	adminHash, err := util.HashPassword(cfg.SeedAdminPassword)
	if err != nil {
		log.Fatalf("hash admin password: %v", err)
	}

	adminRole := user.Role(cfg.SeedAdminRole)
	if adminRole != user.RoleAdmin && adminRole != user.RoleSuperAdmin {
		adminRole = user.RoleSuperAdmin
	}

	admin := &user.User{
		ID:           uuid.New(),
		Name:         "Admin",
		Email:        util.SanitizeEmail(cfg.SeedAdminEmail),
		PasswordHash: adminHash,
		Role:         adminRole,
		Status:       user.StatusActive,
	}
	if err := userRepo.UpsertByEmail(ctx, admin); err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	log.Printf("seeded admin: %s", admin.Email)

	sampleUsers := []struct {
		name     string
		email    string
		password string
	}{
		{"Alice Johnson", "alice@example.com", "password123"},
		{"Bob Smith", "bob@example.com", "password123"},
		{"Carol Williams", "carol@example.com", "password123"},
		{"David Brown", "david@example.com", "password123"},
	}

	var seededUsers []*user.User
	for _, su := range sampleUsers {
		hash, err := util.HashPassword(su.password)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		u := &user.User{
			ID:           uuid.New(),
			Name:         su.name,
			Email:        util.SanitizeEmail(su.email),
			PasswordHash: hash,
			Role:         user.RoleAdmin,
			Status:       user.StatusActive,
		}
		if err := userRepo.UpsertByEmail(ctx, u); err != nil {
			log.Printf("skip user %s: %v", su.email, err)
			existing, findErr := userRepo.FindByEmail(ctx, u.Email)
			if findErr != nil {
				continue
			}
			seededUsers = append(seededUsers, existing)
			continue
		}
		seededUsers = append(seededUsers, u)
		log.Printf("seeded user: %s", u.Email)
	}

	existingLogs, _ := logRepo.Count(ctx)
	if existingLogs >= 10 {
		log.Printf("logs already seeded (%d documents), skipping", existingLogs)
		return
	}

	now := time.Now().UTC()
	adminID := admin.ID.String()

	logEntries := []audit.UserLog{
		{
			UserID: adminID,
			Event:  audit.EventUserCreated,
			Data: audit.LogData{
				TargetUserID: seededUsers[0].ID.String(),
				TargetEmail:  seededUsers[0].Email,
				Snapshot: map[string]interface{}{
					"name": seededUsers[0].Name, "email": seededUsers[0].Email, "status": "ACTIVE",
				},
			},
			CreatedAt: now.Add(-72 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserCreated,
			Data: audit.LogData{
				TargetUserID: seededUsers[1].ID.String(),
				TargetEmail:  seededUsers[1].Email,
				Snapshot: map[string]interface{}{
					"name": seededUsers[1].Name, "email": seededUsers[1].Email, "status": "ACTIVE",
				},
			},
			CreatedAt: now.Add(-68 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserUpdated,
			Data: audit.LogData{
				TargetUserID: seededUsers[0].ID.String(),
				TargetEmail:  seededUsers[0].Email,
				Changes: map[string]interface{}{
					"name": map[string]string{"from": "Alice", "to": seededUsers[0].Name},
				},
			},
			CreatedAt: now.Add(-48 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserUpdated,
			Data: audit.LogData{
				TargetUserID: seededUsers[1].ID.String(),
				TargetEmail:  seededUsers[1].Email,
				Changes: map[string]interface{}{
					"email": map[string]string{"from": "bob@test.com", "to": seededUsers[1].Email},
				},
			},
			CreatedAt: now.Add(-40 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserCreated,
			Data: audit.LogData{
				TargetUserID: seededUsers[2].ID.String(),
				TargetEmail:  seededUsers[2].Email,
				Snapshot: map[string]interface{}{
					"name": seededUsers[2].Name, "email": seededUsers[2].Email, "status": "ACTIVE",
				},
			},
			CreatedAt: now.Add(-36 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserUpdated,
			Data: audit.LogData{
				TargetUserID: seededUsers[2].ID.String(),
				TargetEmail:  seededUsers[2].Email,
				Changes: map[string]interface{}{
					"name": map[string]string{"from": "Carol", "to": seededUsers[2].Name},
				},
			},
			CreatedAt: now.Add(-24 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserCreated,
			Data: audit.LogData{
				TargetUserID: seededUsers[3].ID.String(),
				TargetEmail:  seededUsers[3].Email,
				Snapshot: map[string]interface{}{
					"name": seededUsers[3].Name, "email": seededUsers[3].Email, "status": "ACTIVE",
				},
			},
			CreatedAt: now.Add(-20 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserDeleted,
			Data: audit.LogData{
				TargetUserID: seededUsers[3].ID.String(),
				TargetEmail:  seededUsers[3].Email,
				Changes: map[string]interface{}{
					"status": map[string]string{"from": "ACTIVE", "to": "DELETED"},
				},
				Snapshot: map[string]interface{}{
					"name": seededUsers[3].Name, "email": seededUsers[3].Email,
				},
			},
			CreatedAt: now.Add(-12 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserUpdated,
			Data: audit.LogData{
				TargetUserID: admin.ID.String(),
				TargetEmail:  admin.Email,
				Changes: map[string]interface{}{
					"name": map[string]string{"from": "Administrator", "to": admin.Name},
				},
			},
			CreatedAt: now.Add(-6 * time.Hour),
		},
		{
			UserID: adminID,
			Event:  audit.EventUserCreated,
			Data: audit.LogData{
				TargetUserID: admin.ID.String(),
				TargetEmail:  admin.Email,
				Snapshot: map[string]interface{}{
					"name": admin.Name, "email": admin.Email, "status": "ACTIVE",
				},
			},
			CreatedAt: now.Add(-1 * time.Hour),
		},
	}

	for _, entry := range logEntries {
		if err := logRepo.Insert(ctx, &entry); err != nil {
			log.Printf("insert log: %v", err)
		}
	}

	log.Println("seed completed")
}
