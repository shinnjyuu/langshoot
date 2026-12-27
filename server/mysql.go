package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

type MySQLStore struct{ db *sql.DB }

const tableOptions = " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci"

var schema = []string{
	`CREATE TABLE IF NOT EXISTS settings (
        k VARCHAR(64) PRIMARY KEY,
        v TEXT NOT NULL,
        updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
    )` + tableOptions,
	`CREATE TABLE IF NOT EXISTS users (
        id BIGINT AUTO_INCREMENT PRIMARY KEY,
        username VARCHAR(64) NOT NULL,
        username_key VARBINARY(128) NOT NULL UNIQUE,
        password_hash VARCHAR(255) NOT NULL,
        token_version BIGINT NOT NULL DEFAULT 0,
        created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
    )` + tableOptions,
	`CREATE TABLE IF NOT EXISTS user_progress (
        user_id BIGINT NOT NULL,
        item_id VARBINARY(96) NOT NULL,
        state VARCHAR(16) NOT NULL,
        correct_count BIGINT NOT NULL,
        wrong_count BIGINT NOT NULL,
        streak BIGINT NOT NULL,
        last_answer TEXT NOT NULL,
        note TEXT NOT NULL,
        next_review_at DATETIME(6),
        updated_at DATETIME(6) NOT NULL,
        PRIMARY KEY (user_id,item_id),
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
    )` + tableOptions,
	`CREATE TABLE IF NOT EXISTS ai_notes (
        user_id BIGINT NOT NULL,
        item_id VARBINARY(96) NOT NULL,
        mode_key VARBINARY(64) NOT NULL,
        insight TEXT NOT NULL,
        updated_at DATETIME(6) NOT NULL,
        PRIMARY KEY (user_id,item_id,mode_key),
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
    )` + tableOptions,
}

func openMySQL(ctx context.Context, dsn string) (*MySQLStore, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Second
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = 30 * time.Second
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = 30 * time.Second
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(5 * time.Minute)
	for _, ddl := range schema {
		if _, err := db.ExecContext(ctx, ddl); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &MySQLStore{db}, nil
}

func (s *MySQLStore) APIKey(ctx context.Context) (string, error) {
	var key string
	err := s.db.QueryRowContext(ctx, "SELECT v FROM settings WHERE k='deepseek_api_key'").Scan(&key)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return key, err
}

func (s *MySQLStore) SetAPIKey(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings (k,v) VALUES ('deepseek_api_key',?)
        ON DUPLICATE KEY UPDATE v=?`, key, key)
	return err
}

func (s *MySQLStore) Users(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.id,u.username,u.created_at,COALESCE(SUM(p.state='mastered'),0),
        COALESCE(SUM(p.state='blind_spot'),0),COALESCE(SUM(p.correct_count+p.wrong_count),0)
        FROM users u LEFT JOIN user_progress p ON p.user_id=u.id
        GROUP BY u.id ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		var created time.Time
		if err := rows.Scan(&u.ID, &u.Username, &created, &u.MasteredCount, &u.BlindSpotCount, &u.AttemptCount); err != nil {
			return nil, err
		}
		u.CreatedAt = created.Format(time.DateOnly)
		users = append(users, u)
	}
	return users, rows.Err()
}

func lookupError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return errNotFound
	}
	return err
}

func (s *MySQLStore) UserByName(ctx context.Context, name string) (User, error) {
	var u User
	err := s.db.QueryRowContext(ctx, "SELECT id,username,password_hash,token_version FROM users WHERE username_key=?", strings.ToLower(name)).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.TokenVersion)
	return u, lookupError(err)
}

func (s *MySQLStore) AccountByID(ctx context.Context, id int64) (Account, error) {
	var a Account
	err := s.db.QueryRowContext(ctx, "SELECT id,username,token_version FROM users WHERE id=?", id).Scan(&a.ID, &a.Username, &a.TokenVersion)
	return a, lookupError(err)
}

func (s *MySQLStore) CreateUser(ctx context.Context, name, hash string) (User, error) {
	now := time.Now().UTC().Truncate(time.Second)
	res, err := s.db.ExecContext(ctx, "INSERT INTO users (username,username_key,password_hash,created_at) VALUES (?,?,?,?)", name, strings.ToLower(name), hash, now)
	var e *mysql.MySQLError
	if errors.As(err, &e) && e.Number == 1062 {
		return User{}, errDuplicate
	}
	if err != nil {
		return User{}, err
	}
	id, err := res.LastInsertId()
	return User{Account: Account{ID: id, Username: name}, CreatedAt: now.Format(time.DateOnly)}, err
}

func changed(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return errNotFound
	}
	return err
}

func (s *MySQLStore) ResetPassword(ctx context.Context, id int64, hash string) error {
	return changed(s.db.ExecContext(ctx, "UPDATE users SET password_hash=?, token_version=token_version+1 WHERE id=?", hash, id))
}

func (s *MySQLStore) DeleteUser(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Lock the parent first so concurrent inserts can't race the child delete.
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=? FOR UPDATE", id).Scan(&id); err != nil {
		return lookupError(err)
	}
	// Both child tables have ON DELETE CASCADE.
	if _, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

const progressColumns = "state,correct_count,wrong_count,streak,last_answer,note,next_review_at,updated_at"

func (p *Progress) destinations() []any {
	return []any{&p.State, &p.CorrectCount, &p.WrongCount, &p.Streak, &p.LastAnswer, &p.Note, &p.NextReviewAt, &p.UpdatedAt}
}

func (s *MySQLStore) Progress(ctx context.Context, uid int64) (map[string]Progress, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT item_id,"+progressColumns+" FROM user_progress WHERE user_id=?", uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]Progress)
	for rows.Next() {
		var id string
		var p Progress
		if err := rows.Scan(append([]any{&id}, p.destinations()...)...); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}

func (s *MySQLStore) UpdateProgress(ctx context.Context, uid int64, itemID string, u ProgressUpdate) (Progress, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Progress{}, err
	}
	defer tx.Rollback()
	// Serialize even the first attempt when there is no progress row to lock.
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=? FOR UPDATE", uid).Scan(&uid); err != nil {
		return Progress{}, lookupError(err)
	}
	var p Progress
	err = tx.QueryRowContext(ctx, "SELECT "+progressColumns+" FROM user_progress WHERE user_id=? AND item_id=?", uid, itemID).Scan(p.destinations()...)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return Progress{}, err
	}
	p = u.apply(p, time.Now().UTC().Truncate(time.Microsecond))
	switch {
	case u.Action == "reset":
		_, err = tx.ExecContext(ctx, "DELETE FROM user_progress WHERE user_id=? AND item_id=?", uid, itemID)
	case missing:
		_, err = tx.ExecContext(ctx, "INSERT INTO user_progress ("+progressColumns+",user_id,item_id) VALUES (?,?,?,?,?,?,?,?,?,?)", append(p.destinations(), uid, itemID)...)
	default:
		_, err = tx.ExecContext(ctx, `UPDATE user_progress SET state=?,correct_count=?,wrong_count=?,streak=?,
            last_answer=?,note=?,next_review_at=?,updated_at=? WHERE user_id=? AND item_id=?`, append(p.destinations(), uid, itemID)...)
	}
	if err != nil {
		return Progress{}, err
	}
	return p, tx.Commit()
}

func (s *MySQLStore) GetAINote(ctx context.Context, uid int64, itemID, mode string) (AINote, error) {
	var note AINote
	err := s.db.QueryRowContext(ctx, "SELECT insight,updated_at FROM ai_notes WHERE user_id=? AND item_id=? AND mode_key=?", uid, itemID, mode).Scan(&note.Raw, &note.UpdatedAt)
	return note, lookupError(err)
}

func (s *MySQLStore) SaveAINote(ctx context.Context, uid int64, itemID, mode, raw string) error {
	now := time.Now().UTC().Truncate(time.Microsecond)
	_, err := s.db.ExecContext(ctx, `INSERT INTO ai_notes (user_id,item_id,mode_key,insight,updated_at) VALUES (?,?,?,?,?)
        ON DUPLICATE KEY UPDATE insight=?,updated_at=?`, uid, itemID, mode, raw, now, raw, now)
	var e *mysql.MySQLError
	if errors.As(err, &e) && e.Number == 1452 {
		return errNotFound
	}
	return err
}
