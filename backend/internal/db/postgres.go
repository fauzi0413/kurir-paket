package db

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"kurir-paket/backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// PlayerRecord adalah tabel PostgreSQL untuk menyimpan profil dan progres pemain secara permanen.
type PlayerRecord struct {
	PlayerID              string `gorm:"primaryKey;size:128"`
	PlayerName            string `gorm:"size:128;not null"`
	Role                  string `gorm:"size:32;default:'player'"`
	Email                 string `gorm:"size:255"`
	AvatarURL            string `gorm:"type:text"`
	PasswordHash         string `gorm:"size:255"`
	TotalSalary          int    `gorm:"default:0"`
	CurrentLevel         int    `gorm:"default:1"`
	HighestUnlockedLevel int    `gorm:"default:1"`
	LevelRecordsJSON     string `gorm:"type:text;default:'{}'"`
	EquippedVehicle      string `gorm:"size:64;default:'starter_pickup'"`
	PurchasedVehiclesJSON string `gorm:"type:text;default:'[\"starter_pickup\"]'"`
	UpdatedAt            time.Time
}

// RefreshTokenRecord adalah tabel PostgreSQL untuk menyimpan refresh token JWT yang aktif.
type RefreshTokenRecord struct {
	Token     string `gorm:"primaryKey;size:512"`
	PlayerID  string `gorm:"size:128;index;not null"`
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (r *PlayerRecord) ToModel() *models.PlayerProfile {
	levelRecords := make(map[string]interface{})
	if r.LevelRecordsJSON != "" {
		_ = json.Unmarshal([]byte(r.LevelRecordsJSON), &levelRecords)
	}
	purchased := []string{"starter_pickup"}
	if r.PurchasedVehiclesJSON != "" {
		var parsed []string
		if err := json.Unmarshal([]byte(r.PurchasedVehiclesJSON), &parsed); err == nil && len(parsed) > 0 {
			purchased = parsed
		}
	}
	return &models.PlayerProfile{
		PlayerID:             r.PlayerID,
		PlayerName:           r.PlayerName,
		Role:                 r.Role,
		Email:                r.Email,
		AvatarURL:            r.AvatarURL,
		TotalSalary:          r.TotalSalary,
		CurrentLevel:         r.CurrentLevel,
		HighestUnlockedLevel: r.HighestUnlockedLevel,
		LevelRecords:         levelRecords,
		EquippedVehicle:      r.EquippedVehicle,
		PurchasedVehicles:    purchased,
		UpdatedTimestamp:     r.UpdatedAt.Unix(),
	}
}

// ConnectNeonDB menghubungkan GORM ke PostgreSQL (Neon DB) menggunakan DATABASE_URL.
func ConnectNeonDB() *gorm.DB {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Println(" [DB Warning] DATABASE_URL tidak ditemukan, menggunakan mode In-Memory sementara.")
		return nil
	}

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf(" [DB Error] Gagal terhubung ke Neon PostgreSQL: %v", err)
	}

	if err := database.AutoMigrate(&PlayerRecord{}, &RefreshTokenRecord{}); err != nil {
		log.Fatalf(" [DB Error] Gagal AutoMigrate tabel PostgreSQL: %v", err)
	}

	log.Println(" [DB] Terhubung ke Neon PostgreSQL (GORM AutoMigrate berhasil).")
	return database
}
