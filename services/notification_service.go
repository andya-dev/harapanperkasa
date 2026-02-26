package services

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
	"warehouse-app/lib"
	"warehouse-app/model"
	"warehouse-app/repository"
)

type NotifType string

const (
	NotifBarangMasuk      NotifType = "BARANG_MASUK"
	NotifBarangKeluar     NotifType = "BARANG_KELUAR"
	NotifKonfirmasiMasuk  NotifType = "KONFIRMASI_MASUK"
	NotifKonfirmasiKeluar NotifType = "KONFIRMASI_KELUAR"
	NotifBatalMasuk       NotifType = "BATAL_MASUK"
	NotifBatalKeluar      NotifType = "BATAL_KELUAR"
	NotifStokRendah       NotifType = "STOK_RENDAH"
)

// WsPayload adalah struct yang dikirim via WebSocket
type WsPayload struct {
	Type      NotifType   `json:"type"`
	Title     string      `json:"title"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	SenderID  string      `json:"sender_id,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

type NotificationService struct {
	hub      *lib.Hub
	repo     repository.NotificationRepository
	userRepo repository.UserRepository
}

func NewNotificationService(hub *lib.Hub, repo repository.NotificationRepository, userRepo repository.UserRepository) NotificationService {
	return NotificationService{hub: hub, repo: repo, userRepo: userRepo}
}

// send simpan ke DB + kirim realtime via WS
func (s *NotificationService) send(targetUserID string, senderID *string, notifType NotifType, title, message string, data interface{}) {

	rawData, err := json.Marshal(data)
	if err != nil {
		log.Printf("[NotifService] marshal data error: %v", err)
		return
	}

	// 1. Simpan ke DB
	n := &model.Notification{
		UserID:   targetUserID,
		Type:     string(notifType),
		Title:    title,
		Message:  message,
		Data:     json.RawMessage(rawData), // ✅
		SenderID: senderID,
	}
	if err := s.repo.Create(n); err != nil {
		log.Printf("[NotifService] failed to save notif to DB for user %s: %v", targetUserID, err)
	}

	// 2. Kirim realtime via WebSocket jika user online
	payload := WsPayload{
		Type:      notifType,
		Title:     title,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
	if senderID != nil {
		payload.SenderID = *senderID
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[NotifService] marshal error: %v", err)
		return
	}

	s.hub.SendToUser(targetUserID, raw)
}

func (s *NotificationService) sendToUsers(targetUserIDs []string, senderID *string, notifType NotifType, title, message string, data interface{}) {
	rawData, err := json.Marshal(data)
	if err != nil {
		log.Printf("[NotifService] marshal data error: %v", err)
		return
	}

	// Bulk insert ke DB
	var notifications []*model.Notification
	for _, uid := range targetUserIDs {
		notifications = append(notifications, &model.Notification{
			UserID:   uid,
			Type:     string(notifType),
			Title:    title,
			Message:  message,
			Data:     json.RawMessage(rawData), // ✅
			SenderID: senderID,
		})
	}
	if err := s.repo.CreateBulk(notifications); err != nil {
		log.Printf("[NotifService] bulk insert error: %v", err)
	}

	// Kirim WS
	payload := WsPayload{
		Type:      notifType,
		Title:     title,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
	if senderID != nil {
		payload.SenderID = *senderID
	}

	raw, _ := json.Marshal(payload)
	for _, uid := range targetUserIDs {
		s.hub.SendToUser(uid, raw)
	}
}

// getUserIDsByRole ambil semua user ID berdasarkan role
func (s *NotificationService) getUserIDsByRole(roleID int) []string {
	users, err := s.userRepo.FindByRoleID(roleID)
	if err != nil {
		log.Printf("[NotifService] failed to get users by role %d: %v", roleID, err)
		return nil
	}
	ids := make([]string, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	return ids
}

// ── CASE 1: Head Warehouse notif barang masuk/keluar baru ────────────────────

func (s *NotificationService) NotifyBarangMasukBaru(senderID string, data interface{}) {
	// Kirim ke semua Head Warehouse (role 2)
	targets := s.getUserIDsByRole(2)
	if len(targets) == 0 {
		return
	}
	sid := senderID
	s.sendToUsers(targets, &sid, NotifBarangMasuk,
		"Barang Masuk Baru",
		"Ada pengajuan barang masuk baru yang perlu dikonfirmasi",
		data,
	)
}

func (s *NotificationService) NotifyBarangKeluarBaru(senderID string, data interface{}) {
	// Kirim ke semua Head Warehouse (role 2)
	targets := s.getUserIDsByRole(2)
	if len(targets) == 0 {
		return
	}
	sid := senderID
	s.sendToUsers(targets, &sid, NotifBarangKeluar,
		"Barang Keluar Baru",
		"Ada pengajuan barang keluar baru yang perlu dikonfirmasi",
		data,
	)
}

// ── CASE 2: Admin Gudang notif konfirmasi ────────────────────────────────────

func (s *NotificationService) NotifyKonfirmasiMasuk(senderID, createdByUserID string, data interface{}) {
	sid := senderID
	s.send(createdByUserID, &sid, NotifKonfirmasiMasuk,
		"Barang Masuk Dikonfirmasi",
		"Pengajuan barang masuk kamu telah dikonfirmasi",
		data,
	)
}

func (s *NotificationService) NotifyKonfirmasiKeluar(senderID, createdByUserID string, data interface{}) {
	sid := senderID
	s.send(createdByUserID, &sid, NotifKonfirmasiKeluar,
		"Barang Keluar Dikonfirmasi",
		"Pengajuan barang keluar kamu telah dikonfirmasi",
		data,
	)
}

func (s *NotificationService) NotifyBatalMasuk(senderID, createdByUserID string, data interface{}) {
	sid := senderID
	s.send(createdByUserID, &sid, NotifBatalMasuk,
		"Barang Masuk Dibatalkan",
		"Pengajuan barang masuk kamu telah dibatalkan",
		data,
	)
}

func (s *NotificationService) NotifyBatalKeluar(senderID, createdByUserID string, data interface{}) {
	sid := senderID
	s.send(createdByUserID, &sid, NotifBatalKeluar,
		"Barang Keluar Dibatalkan",
		"Pengajuan barang keluar kamu telah dibatalkan",
		data,
	)
}

// ── CASE 3: Admin Gudang notif stok minimum ─────────────────────────────────

func (s *NotificationService) NotifyStokRendah(barangID, namaBarang string, stok, stokMinimum int) {
	// Kirim ke semua Admin Gudang (role 3)
	targets := s.getUserIDsByRole(3)
	if len(targets) == 0 {
		return
	}
	data := map[string]interface{}{
		"barang_id":    barangID,
		"barang_nama":  namaBarang,
		"stok":         stok,
		"stok_minimum": stokMinimum,
	}
	s.sendToUsers(targets, nil, NotifStokRendah,
		"Peringatan Stok Rendah",
		namaBarang+" stok tersisa "+itoa(stok)+" (minimum: "+itoa(stokMinimum)+")",
		data,
	)
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
