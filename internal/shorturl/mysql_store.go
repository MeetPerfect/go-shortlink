package shorturl

import (
	"database/sql"
	"errors"
	"time"

	mysql "github.com/go-sql-driver/mysql"
)

type MySQLStore struct {
	db *sql.DB
}

func NewMySQLStore(db *sql.DB) *MySQLStore {
	return &MySQLStore{db: db}
}

const linkColumns = "code, url, clicks, created_at, expires_at"

// 查询单条记录，返回 Link 对象。
func scanLink(row *sql.Row) (*Link, error) {
	var link Link
	var expiresAt sql.NullTime
	// 扫描数据库行
	if err := row.Scan(
		&link.Code,
		&link.URL,
		&link.Clicks,
		&link.CreatedAt,
		&expiresAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 重置 ExpiresAt 字段，如果数据库里是 NULL，就保持为 nil。
	if expiresAt.Valid {
		link.ExpiresAt = &expiresAt.Time
	}

	return &link, nil
}

// Save 将 Link 保存到 MySQL 数据库中。
func (s *MySQLStore) Save(link *Link) error {
	var expiresAt any
	// 如果 ExpiresAt 是 nil，无过期时间
	if link.ExpiresAt != nil {
		expiresAt = link.ExpiresAt.UTC()
	}

	_, err := s.db.Exec(
		`INSERT INTO short_links (code, url, clicks, created_at, expires_at)
         VALUES (?, ?, ?, ?, ?)`,
		link.Code,
		link.URL,
		link.Clicks,
		link.CreatedAt.UTC(),
		expiresAt,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrCodeExists
		}
		return err
	}
	return nil
}

func (s *MySQLStore) Get(code string) (*Link, error) {
	row := s.db.QueryRow(
		`SELECT `+linkColumns+` FROM short_links WHERE code = ?`,
		code,
	)
	return scanLink(row)
}

func (s *MySQLStore) IncrementClicks(code string) (*Link, error) {
	// 使用事务，保证原子性
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	// 确保事务在函数退出时回滚，如果提交成功，Rollback 会被忽略。
	defer tx.Rollback()

	// select ... for update，锁住这一行，避免并发冲突。
	link, err := scanLink(tx.QueryRow(
		`SELECT `+linkColumns+` FROM short_links WHERE code = ? FOR UPDATE`,
		code,
	))

	if err != nil {
		return nil, err
	}

	// 查验是否过期
	if link.Expired(time.Now()) {
		return nil, ErrExpired
	}

	if _, err := tx.Exec(
		`UPDATE short_links SET clicks = clicks + 1 WHERE code = ?`,
		code,
	); err != nil {
		return nil, err
	}

	link.Clicks++ // 更新内存中的点击数，返回给调用方

	// 提交事务
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return link, nil
}

func (s *MySQLStore) IncrementClicksBy(code string, amount int64) error {
	if amount <= 0 {
		return nil
	}
	_, err := s.db.Exec(
		`UPDATE short_links SET clicks = clicks + ? WHERE code = ?`,
		amount,
		code,
	)
	return err
}
