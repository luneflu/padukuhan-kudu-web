package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"padukuhan-kudu-web/internal/api"
)

var (
	ErrNotFound      = api.NewProblem(api.CodeNotFound, "Pengguna tidak ditemukan.")
	ErrEmailTaken    = api.NewProblem(api.CodeEmailTaken, "Email sudah terdaftar.")
	ErrInvalidEmail  = api.NewProblem(api.CodeInvalidEmail, "Format email tidak valid.")
	ErrEmptyPassword = api.NewProblem(api.CodeEmptyPass, "Kata sandi wajib diisi.")
	ErrEmptyName     = api.NewProblem(api.CodeEmptyName, "Nama wajib diisi.")
	ErrWrongPassword = api.NewProblem(api.CodeWrongPass, "Email atau kata sandi salah.")
	DefaultRoles     = []string{"admin", "editor"}
)

type User struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type Repo struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repo { return &Repo{db: db} }

func (r *Repo) List(ctx context.Context) ([]User, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, name, email, role, created_at, updated_at FROM users WHERE deleted_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *Repo) Count(ctx context.Context) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE deleted_at IS NULL`).Scan(&n)
	return n, err
}

func (r *Repo) Get(ctx context.Context, id int64) (User, error) {
	var u User
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, role, created_at, updated_at FROM users WHERE id = ? AND deleted_at IS NULL`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

// GetByEmail includes the password hash for authentication.
func (r *Repo) GetByEmail(ctx context.Context, email string) (User, string, error) {
	var u User
	var hash string
	err := r.db.QueryRowContext(ctx,
		`SELECT id, name, email, role, password, created_at, updated_at FROM users WHERE email = ? AND deleted_at IS NULL`,
		strings.ToLower(strings.TrimSpace(email))).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &hash, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, "", ErrNotFound
	}
	return u, hash, err
}

type Input struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (in *Input) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.Name == "" {
		return ErrEmptyName
	}
	if !strings.Contains(in.Email, "@") {
		return ErrInvalidEmail
	}
	if in.Role == "" {
		in.Role = "admin"
	}
	return nil
}

func (r *Repo) Create(ctx context.Context, in Input) (User, error) {
	if err := in.validate(); err != nil {
		return User{}, err
	}
	if strings.TrimSpace(in.Password) == "" {
		return User{}, ErrEmptyPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	now := time.Now().UTC()
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (name, email, password, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		in.Name, in.Email, string(hash), in.Role, now, now)
	if err != nil {
		if isDuplicate(err) {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	id, _ := res.LastInsertId()
	return r.Get(ctx, id)
}

func (r *Repo) Update(ctx context.Context, id int64, in Input) (User, error) {
	if err := in.validate(); err != nil {
		return User{}, err
	}
	now := time.Now().UTC()

	var err error
	if strings.TrimSpace(in.Password) != "" {
		hash, hErr := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if hErr != nil {
			return User{}, hErr
		}
		_, err = r.db.ExecContext(ctx,
			`UPDATE users SET name = ?, email = ?, role = ?, password = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
			in.Name, in.Email, in.Role, string(hash), now, id)
	} else {
		_, err = r.db.ExecContext(ctx,
			`UPDATE users SET name = ?, email = ?, role = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
			in.Name, in.Email, in.Role, now, id)
	}
	if err != nil {
		if isDuplicate(err) {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}
	return r.Get(ctx, id)
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE users SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		time.Now().UTC(), time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Authenticate verifies credentials and returns the user on success.
func (r *Repo) Authenticate(ctx context.Context, email, password string) (User, error) {
	u, hash, err := r.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return User{}, ErrWrongPassword
		}
		return User{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, ErrWrongPassword
	}
	return u, nil
}

func isDuplicate(err error) bool {
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "unique") || strings.Contains(s, "duplicate")
}
