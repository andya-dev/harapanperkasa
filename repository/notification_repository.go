package repository

import (
	"encoding/json"
	"warehouse-app/model"

	"github.com/jmoiron/sqlx"
)

type NotificationRepository interface {
	Create(n *model.Notification) error
	CreateBulk(notifications []*model.Notification) error
	FindByUserID(userID string, limit, offset int) ([]model.Notification, error)
	CountUnread(userID string) (int, error)
	MarkAsRead(id, userID string) error
	MarkAllAsRead(userID string) error
}

type notificationRepository struct{ db *sqlx.DB }

func NewNotificationRepository(db *sqlx.DB) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Create(n *model.Notification) error {
	dataJSON, _ := json.Marshal(n.Data)
	_, err := r.db.Exec(`
		INSERT INTO notifications (user_id, type, title, message, data, sender_id)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		n.UserID, n.Type, n.Title, n.Message, dataJSON, n.SenderID,
	)
	return err
}

func (r *notificationRepository) CreateBulk(notifications []*model.Notification) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, n := range notifications {
		dataJSON, _ := json.Marshal(n.Data)
		_, err := tx.Exec(`
			INSERT INTO notifications (user_id, type, title, message, data, sender_id)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			n.UserID, n.Type, n.Title, n.Message, dataJSON, n.SenderID,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *notificationRepository) FindByUserID(userID string, limit, offset int) ([]model.Notification, error) {
	var list []model.Notification
	err := r.db.Select(&list, `
		SELECT id, user_id, type, title, message, data, sender_id, is_read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`,
		userID, limit, offset,
	)
	return list, err
}

func (r *notificationRepository) CountUnread(userID string) (int, error) {
	var count int
	err := r.db.Get(&count, `SELECT COUNT(*) FROM notifications WHERE user_id=$1 AND is_read=FALSE`, userID)
	return count, err
}

func (r *notificationRepository) MarkAsRead(id, userID string) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read=TRUE WHERE id=$1 AND user_id=$2`, id, userID)
	return err
}

func (r *notificationRepository) MarkAllAsRead(userID string) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read=TRUE WHERE user_id=$1 AND is_read=FALSE`, userID)
	return err
}
