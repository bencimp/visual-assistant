package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Image struct {
	ID        string    `json:"id"`
	Filename  string    `json:"filename"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        string    `json:"id"`
	ImageID   string    `json:"image_id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Ping() error {
	return s.db.PingContext(context.Background())
}

func (s *Store) Migrate() error {
	_, err := s.db.ExecContext(context.Background(), `
		CREATE TABLE IF NOT EXISTS images (
			id       UUID PRIMARY KEY,
			filename TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS messages (
			id         UUID PRIMARY KEY,
			image_id   UUID NOT NULL REFERENCES images(id),
			role       TEXT NOT NULL,
			content    TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	return err
}

func (s *Store) SaveImage(id, filename string) error {
	_, err := s.db.ExecContext(context.Background(),
		`INSERT INTO images (id, filename) VALUES ($1, $2)`, id, filename)
	return err
}

func (s *Store) ImageExists(id string) (bool, error) {
	var exists bool
	err := s.db.QueryRowContext(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM images WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (s *Store) AppendMessage(imageID, role, content string) error {
	_, err := s.db.ExecContext(context.Background(),
		`INSERT INTO messages (id, image_id, role, content) VALUES ($1, $2, $3, $4)`,
		uuid.New().String(), imageID, role, content)
	return err
}

func (s *Store) GetMessages(imageID string) ([]Message, error) {
	rows, err := s.db.QueryContext(context.Background(),
		`SELECT id, image_id, role, content, created_at FROM messages
		 WHERE image_id = $1 ORDER BY created_at`, imageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	msgs := []Message{}
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.ImageID, &m.Role, &m.Content, &m.CreatedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}
