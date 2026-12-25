package api

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"time"

	"kurir-paket/backend/internal/auth"
	"kurir-paket/backend/internal/db"
	"kurir-paket/backend/internal/dispatcher"
	"kurir-paket/backend/internal/models"
	"kurir-paket/backend/internal/physics"

	"gorm.io/gorm"
)

type adminOTPEntry struct {
	Code      string
	ExpiresAt time.Time
}

type ServerHandler struct {
	db            *gorm.DB
	dispatcher    *dispatcher.Dispatcher
	mu            sync.RWMutex
	users         map[string]*models.UserAccount
	profiles      map[string]*models.PlayerProfile
	refreshTokens map[string]string
	adminOTPs     map[string]adminOTPEntry
	vehicles      []models.VehicleItem
}

func NewServerHandler() *ServerHandler {
	return &ServerHandler{
		db:            db.ConnectNeonDB(),
		dispatcher:    dispatcher.NewDispatcher(),
		users:         make(map[string]*models.UserAccount),
		profiles:      make(map[string]*models.PlayerProfile),
		refreshTokens: make(map[string]string),
		adminOTPs:     make(map[string]adminOTPEntry),
		vehicles: []models.VehicleItem{
			{ID: "courier_van", Name: "Eco Van 1.0", Tier: "Starter", Price: 0, TopSpeed: 0.56, Accel: 0.015, Capacity: 3, ColorHex: "#2563eb", Description: "Mobil box standar pengantaran kota."},
			{ID: "turbo_pickup", Name: "Turbo Pickup X", Tier: "Mid", Price: 1500000, TopSpeed: 0.65, Accel: 0.020, Capacity: 4, ColorHex: "#059669", Description: "Pick-up bertenaga tinggi untuk rute menanjak."},
			{ID: "electric_truck", Name: "Volt Cargo Heavy", Tier: "Pro", Price: 3500000, TopSpeed: 0.72, Accel: 0.024, Capacity: 5, ColorHex: "#d97706", Description: "Truk kargo listrik dengan kapasitas muatan besar."},
			{ID: "cyber_express", Name: "Hyper Delivery 2077", Tier: "Legendary", Price: 8000000, TopSpeed: 0.85, Accel: 0.030, Capacity: 6, ColorHex: "#7c3aed", Description: "Kendaraan prototipe futuristik kecepatan maksimal."},
		},
	}
}

func EnableCORS(w *http.ResponseWriter, r *http.Request) {
	allowed := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowed == "" || allowed == "*" {
		if origin := r.Header.Get("Origin"); origin != "" {
			allowed = origin
		} else {
			allowed = "*"
		}
	}
	(*w).Header().Set("Access-Control-Allow-Origin", allowed)
	(*w).Header().Set("Access-Control-Allow-Credentials", "true")
	(*w).Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	(*w).Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
}

func setRefreshCookie(w http.ResponseWriter, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 60 * 60,
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (h *ServerHandler) extractBearerClaims(r *http.Request) (*auth.Claims, bool) {
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, false
	}
	tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if tokenStr == "" {
		return nil, false
	}
	claims, err := auth.VerifyJWT(tokenStr, "access")
	if err != nil {
		return nil, false
	}
	return claims, true
}

func (h *ServerHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(req.Username)
	if username == "" || len(req.Password) < 4 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Username wajib diisi dan password minimal 4 karakter",
		})
		return
	}

	playerID := strings.ToLower(username)

	h.mu.Lock()
	if _, exists := h.users[playerID]; exists {
		h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Username sudah terdaftar, silakan login",
		})
		return
	}

	h.users[playerID] = &models.UserAccount{
		PlayerID:     playerID,
		PlayerName:   username,
		PasswordHash: auth.HashPassword(req.Password),
	}
	profile := &models.PlayerProfile{
		PlayerID:             playerID,
		PlayerName:           username,
		TotalSalary:          0,
		CurrentLevel:         1,
		HighestUnlockedLevel: 1,
		LevelRecords:         make(map[string]interface{}),
		EquippedVehicle:      "starter_pickup",
		PurchasedVehicles:    []string{"starter_pickup"},
		UpdatedTimestamp:     time.Now().Unix(),
	}
	h.profiles[playerID] = profile

	accessToken, refreshToken, err := auth.GenerateTokenPair(playerID, username, "player")
	if err == nil {
		h.refreshTokens[refreshToken] = playerID
	}
	h.mu.Unlock()

	if err != nil {
		http.Error(w, "Failed to generate tokens", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		Success:      true,
		Message:      "Registrasi berhasil",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Profile:      profile,
	})
}

func (h *ServerHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	playerID := strings.ToLower(strings.TrimSpace(req.Username))

	h.mu.Lock()
	user, exists := h.users[playerID]
	if !exists || !auth.CheckPassword(req.Password, user.PasswordHash) {
		h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Username atau password salah",
		})
		return
	}

	profile := h.profiles[playerID]
	accessToken, refreshToken, err := auth.GenerateTokenPair(user.PlayerID, user.PlayerName, "player")
	if err == nil {
		h.refreshTokens[refreshToken] = user.PlayerID
	}
	h.mu.Unlock()

	if err != nil {
		http.Error(w, "Failed to generate tokens", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		Success:      true,
		Message:      "Login berhasil",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Profile:      profile,
	})
}

func (h *ServerHandler) GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.GoogleAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.IDToken) == "" {
		http.Error(w, "Invalid Google ID token payload", http.StatusBadRequest)
		return
	}

	// Verifikasi Google ID Token melalui Google tokeninfo endpoint
	resp, err := http.Get("https://oauth2.googleapis.com/tokeninfo?id_token=" + req.IDToken)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Token Google tidak valid atau kedaluwarsa",
		})
		return
	}
	defer resp.Body.Close()

	var tokenInfo struct {
		Sub     string `json:"sub"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
		Aud     string `json:"aud"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenInfo); err != nil || tokenInfo.Sub == "" {
		http.Error(w, "Failed to parse Google token info", http.StatusUnauthorized)
		return
	}

	if expectedClientID := os.Getenv("GOOGLE_CLIENT_ID"); expectedClientID != "" && tokenInfo.Aud != expectedClientID {
		http.Error(w, "Google Client ID mismatch", http.StatusUnauthorized)
		return
	}

	playerID := "google_" + tokenInfo.Sub
	playerName := tokenInfo.Name
	if playerName == "" {
		playerName = tokenInfo.Email
	}
	if playerName == "" {
		playerName = "Kurir Google"
	}

	var profile *models.PlayerProfile
	if h.db != nil {
		var rec db.PlayerRecord
		err := h.db.Where("player_id = ?", playerID).First(&rec).Error
		if err == gorm.ErrRecordNotFound {
			rec = db.PlayerRecord{
				PlayerID:              playerID,
				PlayerName:            playerName,
				Email:                 tokenInfo.Email,
				AvatarURL:             tokenInfo.Picture,
				TotalSalary:           0,
				CurrentLevel:          1,
				HighestUnlockedLevel:  1,
				LevelRecordsJSON:      "{}",
				EquippedVehicle:       "starter_pickup",
				PurchasedVehiclesJSON: `["starter_pickup"]`,
			}
			h.db.Create(&rec)
		} else if err == nil {
			h.db.Model(&rec).Updates(map[string]interface{}{
				"player_name": playerName,
				"email":       tokenInfo.Email,
				"avatar_url":  tokenInfo.Picture,
			})
		}
		profile = rec.ToModel()
	} else {
		h.mu.Lock()
		var exists bool
		profile, exists = h.profiles[playerID]
		if !exists {
			profile = &models.PlayerProfile{
				PlayerID:             playerID,
				PlayerName:           playerName,
				Email:                tokenInfo.Email,
				AvatarURL:            tokenInfo.Picture,
				TotalSalary:          0,
				CurrentLevel:         1,
				HighestUnlockedLevel: 1,
				LevelRecords:         make(map[string]interface{}),
				EquippedVehicle:      "starter_pickup",
				PurchasedVehicles:    []string{"starter_pickup"},
				UpdatedTimestamp:     time.Now().Unix(),
			}
			h.profiles[playerID] = profile
		}
		h.mu.Unlock()
	}

	accessToken, refreshToken, genErr := auth.GenerateTokenPair(playerID, playerName, "player")
	if genErr == nil {
		if h.db != nil {
			h.db.Create(&db.RefreshTokenRecord{
				Token:     refreshToken,
				PlayerID:  playerID,
				ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
			})
		} else {
			h.mu.Lock()
			h.refreshTokens[refreshToken] = playerID
			h.mu.Unlock()
		}
	}

	if genErr != nil {
		http.Error(w, "Failed to generate tokens", http.StatusInternalServerError)
		return
	}

	setRefreshCookie(w, refreshToken)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		Success:      true,
		Message:      "Login Google SSO berhasil",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Profile:      profile,
	})
}

func (h *ServerHandler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var refreshToken string
	if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
		refreshToken = cookie.Value
	} else {
		var req models.RefreshRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			refreshToken = req.RefreshToken
		}
	}
	if refreshToken == "" {
		http.Error(w, "Missing refresh token", http.StatusUnauthorized)
		return
	}

	claims, err := auth.VerifyJWT(refreshToken, "refresh")
	if err != nil {
		clearRefreshCookie(w)
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	var accessToken, newRefreshToken string
	var genErr error
	var profile *models.PlayerProfile

	if h.db != nil {
		var rtRec db.RefreshTokenRecord
		if err := h.db.Where("token = ? AND player_id = ?", refreshToken, claims.PlayerID).First(&rtRec).Error; err != nil {
			clearRefreshCookie(w)
			http.Error(w, "Refresh token revoked", http.StatusUnauthorized)
			return
		}
		h.db.Where("token = ?", refreshToken).Delete(&db.RefreshTokenRecord{})
		accessToken, newRefreshToken, genErr = auth.GenerateTokenPair(claims.PlayerID, claims.PlayerName, claims.Role)
		if genErr == nil {
			h.db.Create(&db.RefreshTokenRecord{
				Token:     newRefreshToken,
				PlayerID:  claims.PlayerID,
				ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
			})
			var pRec db.PlayerRecord
			if err := h.db.Where("player_id = ?", claims.PlayerID).First(&pRec).Error; err == nil {
				profile = pRec.ToModel()
			}
		}
	} else {
		h.mu.Lock()
		storedPlayerID, ok := h.refreshTokens[refreshToken]
		if !ok || storedPlayerID != claims.PlayerID {
			h.mu.Unlock()
			clearRefreshCookie(w)
			http.Error(w, "Refresh token revoked", http.StatusUnauthorized)
			return
		}
		delete(h.refreshTokens, refreshToken)
		accessToken, newRefreshToken, genErr = auth.GenerateTokenPair(claims.PlayerID, claims.PlayerName, claims.Role)
		if genErr == nil {
			h.refreshTokens[newRefreshToken] = claims.PlayerID
		}
		profile = h.profiles[claims.PlayerID]
		h.mu.Unlock()
	}

	if genErr != nil {
		http.Error(w, "Failed to refresh token", http.StatusInternalServerError)
		return
	}

	setRefreshCookie(w, newRefreshToken)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		Success:      true,
		Message:      "Token refreshed",
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		Profile:      profile,
	})
}

func (h *ServerHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if cookie, err := r.Cookie("refresh_token"); err == nil && cookie.Value != "" {
		if h.db != nil {
			h.db.Where("token = ?", cookie.Value).Delete(&db.RefreshTokenRecord{})
		} else {
			h.mu.Lock()
			delete(h.refreshTokens, cookie.Value)
			h.mu.Unlock()
		}
	}
	var req models.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.RefreshToken != "" {
		h.mu.Lock()
		delete(h.refreshTokens, req.RefreshToken)
		h.mu.Unlock()
	}
	clearRefreshCookie(w)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Logged out",
	})
}

func (h *ServerHandler) AdminRequestOTPHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	allowedEmail := os.Getenv("ADMIN_EMAIL")
	if allowedEmail == "" {
		allowedEmail = "fauzi.ap.0413@gmail.com"
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email != strings.ToLower(allowedEmail) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Email tidak terdaftar sebagai Admin",
		})
		return
	}

	n, _ := rand.Int(rand.Reader, big.NewInt(900000))
	otpCode := fmt.Sprintf("%06d", n.Int64()+100000)

	h.mu.Lock()
	h.adminOTPs[email] = adminOTPEntry{
		Code:      otpCode,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	h.mu.Unlock()

	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}
	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "587"
	}
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")

	if smtpUser != "" && smtpPass != "" {
		subject := "Subject: Kode OTP Admin - Warehouse Express 3D\r\n"
		mime := "MIME-version: 1.0;\r\nContent-Type: text/plain; charset=\"UTF-8\";\r\n\r\n"
		body := fmt.Sprintf("Kode OTP Admin Anda adalah: %s\nBerlaku selama 24 jam. Jangan bagikan kode ini kepada siapa pun.", otpCode)
		authSMTP := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
		if err := smtp.SendMail(smtpHost+":"+smtpPort, authSMTP, smtpUser, []string{email}, []byte(subject+mime+body)); err != nil {
			log.Printf(" [Admin OTP] Gagal mengirim email ke %s: %v", email, err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"message": "Gagal mengirim email OTP. Periksa konfigurasi SMTP_USER/SMTP_PASS.",
			})
			return
		}
	} else {
		log.Printf(" [Admin OTP] SMTP_USER/SMTP_PASS belum diisi. Kode OTP untuk %s: %s", email, otpCode)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Kode OTP telah dikirim ke " + email,
	})
}

func (h *ServerHandler) AdminVerifyOTPHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)

	h.mu.Lock()
	entry, exists := h.adminOTPs[email]
	if !exists || time.Now().After(entry.ExpiresAt) || entry.Code != code {
		h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"message": "Kode OTP salah atau sudah kedaluwarsa",
		})
		return
	}
	delete(h.adminOTPs, email)
	h.mu.Unlock()

	adminID := "admin_" + email
	accessToken, refreshToken, err := auth.GenerateTokenPair(adminID, "Admin", "admin")
	if err != nil {
		http.Error(w, "Failed to generate admin tokens", http.StatusInternalServerError)
		return
	}

	if h.db != nil {
		h.db.Create(&db.RefreshTokenRecord{
			Token:     refreshToken,
			PlayerID:  adminID,
			ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		})
	} else {
		h.mu.Lock()
		h.refreshTokens[refreshToken] = adminID
		h.mu.Unlock()
	}

	setRefreshCookie(w, refreshToken)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.AuthResponse{
		Success:      true,
		Message:      "Login Admin berhasil",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Profile: &models.PlayerProfile{
			PlayerID:   adminID,
			PlayerName: "Admin",
			Email:      email,
			Role:       "admin",
		},
	})
}

func (h *ServerHandler) requireAdminClaims(r *http.Request) (*auth.Claims, bool) {
	claims, ok := h.extractBearerClaims(r)
	if !ok || claims.Role != "admin" {
		return nil, false
	}
	return claims, true
}

func (h *ServerHandler) AdminListPlayersHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if _, ok := h.requireAdminClaims(r); !ok {
		http.Error(w, "Forbidden: admin role required", http.StatusForbidden)
		return
	}

	var list []*models.PlayerProfile
	if h.db != nil {
		var recs []db.PlayerRecord
		h.db.Order("updated_at desc").Find(&recs)
		for i := range recs {
			list = append(list, recs[i].ToModel())
		}
	} else {
		h.mu.RLock()
		for _, p := range h.profiles {
			list = append(list, p)
		}
		h.mu.RUnlock()
	}

	if list == nil {
		list = []*models.PlayerProfile{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"players": list,
	})
}

func (h *ServerHandler) AdminUpdatePlayerHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := h.requireAdminClaims(r); !ok {
		http.Error(w, "Forbidden: admin role required", http.StatusForbidden)
		return
	}

	var req struct {
		PlayerID     string `json:"playerId"`
		TotalSalary  int    `json:"totalSalary"`
		CurrentLevel int    `json:"currentLevel"`
		Role         string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PlayerID == "" {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	if req.Role != "admin" {
		req.Role = "player"
	}

	if h.db != nil {
		h.db.Model(&db.PlayerRecord{}).Where("player_id = ?", req.PlayerID).Updates(map[string]interface{}{
			"total_salary":  req.TotalSalary,
			"current_level": req.CurrentLevel,
			"role":          req.Role,
		})
	} else {
		h.mu.Lock()
		if p, ok := h.profiles[req.PlayerID]; ok {
			p.TotalSalary = req.TotalSalary
			p.CurrentLevel = req.CurrentLevel
			p.Role = req.Role
		}
		h.mu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Data pemain berhasil diperbarui",
	})
}

func (h *ServerHandler) AdminDeletePlayerHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := h.requireAdminClaims(r); !ok {
		http.Error(w, "Forbidden: admin role required", http.StatusForbidden)
		return
	}

	var req struct {
		PlayerID string `json:"playerId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.PlayerID == "" {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	if h.db != nil {
		h.db.Where("player_id = ?", req.PlayerID).Delete(&db.PlayerRecord{})
	} else {
		h.mu.Lock()
		delete(h.profiles, req.PlayerID)
		h.mu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Data pemain berhasil dihapus",
	})
}

func (h *ServerHandler) AdminBroadcastHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := h.requireAdminClaims(r); !ok {
		http.Error(w, "Forbidden: admin role required", http.StatusForbidden)
		return
	}

	var req struct {
		Subject string `json:"subject"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Subject) == "" || strings.TrimSpace(req.Message) == "" {
		http.Error(w, "Subject and message are required", http.StatusBadRequest)
		return
	}

	var recipients []string
	if h.db != nil {
		var recs []db.PlayerRecord
		h.db.Select("email").Where("email <> ''").Find(&recs)
		for _, rec := range recs {
			if strings.Contains(rec.Email, "@") {
				recipients = append(recipients, rec.Email)
			}
		}
	} else {
		h.mu.RLock()
		for _, p := range h.profiles {
			if strings.Contains(p.Email, "@") {
				recipients = append(recipients, p.Email)
			}
		}
		h.mu.RUnlock()
	}

	if len(recipients) == 0 {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"sent":    0,
			"message": "Tidak ada email user yang terdaftar untuk dikirimi broadcast",
		})
		return
	}

	smtpHost := os.Getenv("SMTP_HOST")
	if smtpHost == "" {
		smtpHost = "smtp.gmail.com"
	}
	smtpPort := os.Getenv("SMTP_PORT")
	if smtpPort == "" {
		smtpPort = "587"
	}
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")

	sentCount := 0
	if smtpUser != "" && smtpPass != "" {
		authSMTP := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)
		for _, to := range recipients {
			msg := []byte(fmt.Sprintf("Subject: %s\r\nMIME-version: 1.0;\r\nContent-Type: text/plain; charset=\"UTF-8\";\r\n\r\n%s", req.Subject, req.Message))
			if err := smtp.SendMail(smtpHost+":"+smtpPort, authSMTP, smtpUser, []string{to}, msg); err == nil {
				sentCount++
			}
		}
	} else {
		log.Printf(" [Admin Broadcast] SMTP belum dikonfigurasi. Simulasi kirim ke %d user: %v", len(recipients), recipients)
		sentCount = len(recipients)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"sent":    sentCount,
		"message": fmt.Sprintf("Broadcast berhasil dikirim ke %d email user", sentCount),
	})
}

func (h *ServerHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "healthy",
		"service":   "Warehouse Express 3D Game Server",
		"timestamp": time.Now().Unix(),
	})
}

func (h *ServerHandler) GetVehiclesHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.vehicles)
}

func (h *ServerHandler) DispatchNextHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := h.extractBearerClaims(r)
	if !ok {
		http.Error(w, "Unauthorized: valid access token required", http.StatusUnauthorized)
		return
	}

	var req models.DispatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	pickedID := h.dispatcher.NextTargetHouse(claims.PlayerID, req.HouseIDs)

	res := models.DispatchResponse{
		TargetHouseID: pickedID,
		Message:       "Target dispatch generated via Go Dispatcher",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *ServerHandler) TelemetryVerifyHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := h.extractBearerClaims(r)
	if !ok {
		http.Error(w, "Unauthorized: valid access token required", http.StatusUnauthorized)
		return
	}

	var req models.TelemetryVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	courier := &physics.Courier{
		ID: claims.PlayerID,
		X:  req.PrevX,
		Z:  req.PrevZ,
	}

	valid, distMoved, maxAllowed := physics.ValidatePlayerStep(
		courier,
		req.NextX,
		req.NextZ,
		req.DeltaMs,
		physics.SurfaceType(req.Surface),
	)

	res := models.TelemetryVerifyResponse{
		Valid:          valid,
		DistanceMoved:  distMoved,
		MaxAllowedDist: maxAllowed,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func (h *ServerHandler) PlayerSaveHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := h.extractBearerClaims(r)
	if !ok {
		http.Error(w, "Unauthorized: valid access token required", http.StatusUnauthorized)
		return
	}

	var profile models.PlayerProfile
	if err := json.NewDecoder(r.Body).Decode(&profile); err != nil {
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	profile.PlayerID = claims.PlayerID
	profile.PlayerName = claims.PlayerName
	profile.UpdatedTimestamp = time.Now().Unix()

	if h.db != nil {
		lrBytes, _ := json.Marshal(profile.LevelRecords)
		pvBytes, _ := json.Marshal(profile.PurchasedVehicles)
		h.db.Model(&db.PlayerRecord{}).Where("player_id = ?", claims.PlayerID).Updates(map[string]interface{}{
			"total_salary":            profile.TotalSalary,
			"current_level":           profile.CurrentLevel,
			"highest_unlocked_level":  profile.HighestUnlockedLevel,
			"level_records_json":      string(lrBytes),
			"equipped_vehicle":        profile.EquippedVehicle,
			"purchased_vehicles_json": string(pvBytes),
		})
	} else {
		h.mu.Lock()
		h.profiles[claims.PlayerID] = &profile
		h.mu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Player profile saved successfully",
		"data":    profile,
	})
}

func (h *ServerHandler) PlayerLoadHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}

	claims, ok := h.extractBearerClaims(r)
	if !ok {
		http.Error(w, "Unauthorized: valid access token required", http.StatusUnauthorized)
		return
	}

	var profile *models.PlayerProfile
	var exists bool
	if h.db != nil {
		var rec db.PlayerRecord
		if err := h.db.Where("player_id = ?", claims.PlayerID).First(&rec).Error; err == nil {
			profile = rec.ToModel()
			exists = true
		}
	} else {
		h.mu.RLock()
		profile, exists = h.profiles[claims.PlayerID]
		h.mu.RUnlock()
	}

	w.Header().Set("Content-Type", "application/json")
	if !exists {
		json.NewEncoder(w).Encode(map[string]interface{}{
			"exists":  false,
			"message": "Profile not found, using default starting profile",
		})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"exists": true,
		"data":   profile,
	})
}

func (h *ServerHandler) LeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	EnableCORS(&w, r)
	if r.Method == http.MethodOptions {
		return
	}

	leaderboard := []models.LeaderboardEntry{
		{Rank: 1, PlayerName: "SpeedyCourier", HighestLevel: 15, TotalSalary: 12500000, VehicleUsed: "Hyper Delivery 2077"},
		{Rank: 2, PlayerName: "CargoKing", HighestLevel: 11, TotalSalary: 8400000, VehicleUsed: "Volt Cargo Heavy"},
		{Rank: 3, PlayerName: "DriftRunner", HighestLevel: 8, TotalSalary: 5100000, VehicleUsed: "Turbo Pickup X"},
		{Rank: 4, PlayerName: "UrbanExpress", HighestLevel: 5, TotalSalary: 2300000, VehicleUsed: "Eco Van 1.0"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(leaderboard)
}
