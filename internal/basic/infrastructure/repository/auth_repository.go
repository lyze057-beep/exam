package repository

import (
	"context"
	"database/sql"

	"6/work/exam/internal/basic/application"

	"github.com/go-sql-driver/mysql"
)

// MySQLUserRepository MySQL 用户仓储
type MySQLUserRepository struct {
	db *sql.DB
}

// NewMySQLUserRepository 创建 MySQL 用户仓储
func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

// SaveUser 保存用户
func (r *MySQLUserRepository) SaveUser(ctx context.Context, user *application.User) error {
	query := `
		INSERT INTO users (phone_number, password, nick_name, avatar, user_type, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		user.PhoneNumber,
		user.Password,
		user.NickName,
		user.Avatar,
		user.UserType,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		if mysqlErr, ok := err.(*mysql.MySQLError); ok && mysqlErr.Number == 1062 {
			return &application.BusinessError{Code: 400, Message: "phone number already registered"}
		}
		return err
	}

	id, err := result.LastInsertId()
	if err == nil {
		user.ID = id
	}
	return nil
}

// GetUserByID 根据 ID 获取用户
func (r *MySQLUserRepository) GetUserByID(ctx context.Context, userID int64) (*application.User, error) {
	query := `
		SELECT id, phone_number, password, nick_name, avatar, user_type, status, created_at, updated_at, last_login_at
		FROM users WHERE id = ?
	`
	user := &application.User{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.PhoneNumber,
		&user.Password,
		&user.NickName,
		&user.Avatar,
		&user.UserType,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUserByPhoneNumber 根据手机号获取用户
func (r *MySQLUserRepository) GetUserByPhoneNumber(ctx context.Context, phoneNumber string) (*application.User, error) {
	query := `
		SELECT id, phone_number, password, nick_name, avatar, user_type, status, created_at, updated_at, last_login_at
		FROM users WHERE phone_number = ?
	`
	user := &application.User{}
	err := r.db.QueryRowContext(ctx, query, phoneNumber).Scan(
		&user.ID,
		&user.PhoneNumber,
		&user.Password,
		&user.NickName,
		&user.Avatar,
		&user.UserType,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.LastLoginAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUser 更新用户
func (r *MySQLUserRepository) UpdateUser(ctx context.Context, user *application.User) error {
	query := `
		UPDATE users 
		SET phone_number = ?, password = ?, nick_name = ?, avatar = ?, user_type = ?, status = ?, updated_at = ?, last_login_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		user.PhoneNumber,
		user.Password,
		user.NickName,
		user.Avatar,
		user.UserType,
		user.Status,
		user.UpdatedAt,
		user.LastLoginAt,
		user.ID,
	)
	return err
}

// DeleteUser 删除用户
func (r *MySQLUserRepository) DeleteUser(ctx context.Context, userID int64) error {
	query := "DELETE FROM users WHERE id = ?"
	_, err := r.db.ExecContext(ctx, query, userID)
	return err
}

// MySQLSMSCodeRepository MySQL 短信码仓储
type MySQLSMSCodeRepository struct {
	db *sql.DB
}

// NewMySQLSMSCodeRepository 创建 MySQL 短信码仓储
func NewMySQLSMSCodeRepository(db *sql.DB) *MySQLSMSCodeRepository {
	return &MySQLSMSCodeRepository{db: db}
}

// SaveCode 保存验证码
func (r *MySQLSMSCodeRepository) SaveCode(ctx context.Context, code *application.SMSVerifyCode) error {
	query := `
		INSERT INTO sms_verify_codes (phone_number, code, purpose, attempts, max_attempts, is_used, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		code.PhoneNumber,
		code.Code,
		code.Purpose,
		code.Attempts,
		code.MaxAttempts,
		code.IsUsed,
		code.ExpiresAt,
		code.CreatedAt,
	)
	return err
}

// GetLatestCode 获取最新的验证码
func (r *MySQLSMSCodeRepository) GetLatestCode(ctx context.Context, phoneNumber string, purpose string) (*application.SMSVerifyCode, error) {
	query := `
		SELECT id, phone_number, code, purpose, attempts, max_attempts, is_used, used_at, expires_at, created_at
		FROM sms_verify_codes
		WHERE phone_number = ? AND purpose = ?
		ORDER BY created_at DESC
		LIMIT 1
	`
	code := &application.SMSVerifyCode{}
	err := r.db.QueryRowContext(ctx, query, phoneNumber, purpose).Scan(
		&code.ID,
		&code.PhoneNumber,
		&code.Code,
		&code.Purpose,
		&code.Attempts,
		&code.MaxAttempts,
		&code.IsUsed,
		&code.UsedAt,
		&code.ExpiresAt,
		&code.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return code, nil
}

// UpdateCode 更新验证码
func (r *MySQLSMSCodeRepository) UpdateCode(ctx context.Context, code *application.SMSVerifyCode) error {
	query := `
		UPDATE sms_verify_codes
		SET code = ?, attempts = ?, is_used = ?, used_at = ?, expires_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		code.Code,
		code.Attempts,
		code.IsUsed,
		code.UsedAt,
		code.ExpiresAt,
		code.ID,
	)
	return err
}

// DeleteExpiredCodes 删除过期的验证码
func (r *MySQLSMSCodeRepository) DeleteExpiredCodes(ctx context.Context) error {
	query := "DELETE FROM sms_verify_codes WHERE expires_at < NOW() OR is_used = TRUE"
	_, err := r.db.ExecContext(ctx, query)
	return err
}

// MySQLSessionRepository MySQL 会话仓储
type MySQLSessionRepository struct {
	db *sql.DB
}

// NewMySQLSessionRepository 创建 MySQL 会话仓储
func NewMySQLSessionRepository(db *sql.DB) *MySQLSessionRepository {
	return &MySQLSessionRepository{db: db}
}

// SaveSession 保存会话
func (r *MySQLSessionRepository) SaveSession(ctx context.Context, session *application.Session) error {
	query := `
		INSERT INTO sessions (id, user_id, token, expires_at, created_at, last_used_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE last_used_at = NOW()
	`
	_, err := r.db.ExecContext(ctx, query,
		session.ID,
		session.UserID,
		session.Token,
		session.ExpiresAt,
		session.CreatedAt,
		session.LastUsedAt,
	)
	return err
}

// GetSession 获取会话
func (r *MySQLSessionRepository) GetSession(ctx context.Context, token string) (*application.Session, error) {
	query := `
		SELECT id, user_id, token, expires_at, created_at, last_used_at
		FROM sessions WHERE token = ? AND expires_at > NOW()
	`
	session := &application.Session{}
	err := r.db.QueryRowContext(ctx, query, token).Scan(
		&session.ID,
		&session.UserID,
		&session.Token,
		&session.ExpiresAt,
		&session.CreatedAt,
		&session.LastUsedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return session, nil
}

// DeleteSession 删除会话
func (r *MySQLSessionRepository) DeleteSession(ctx context.Context, token string) error {
	query := "DELETE FROM sessions WHERE token = ?"
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}

// DeleteExpiredSessions 删除过期的会话
func (r *MySQLSessionRepository) DeleteExpiredSessions(ctx context.Context) error {
	query := "DELETE FROM sessions WHERE expires_at < NOW()"
	_, err := r.db.ExecContext(ctx, query)
	return err
}
