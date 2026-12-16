// Package pin keeps and checks customers' transaction PINs (app spec §6.2).
//
// A PIN has only 10^6 possibilities, so a plain hash would fall to a stolen copy of the table.
// The stored value is argon2id(HMAC_KMS(pepper, pin), salt): the HMAC is computed by KMS, so
// without permission to call KMS the table is useless.
package pin

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

const (
	// MaxFailures wrong PINs in a row lock the PIN for LockFor.
	MaxFailures = 5
	LockFor     = 15 * time.Minute

	saltSize = 16
	hashSize = 32
	// each hash takes about Memory KiB; limiting how many run at once keeps the pod inside its RAM
	parallelHashes = 2
)

var (
	ErrInvalidPIN = errors.New("PIN must be exactly 6 digits")
	ErrWeakPIN    = errors.New("PIN is too easy to guess")
	ErrAlreadySet = errors.New("PIN is already set")
	ErrNotSet     = errors.New("PIN is not set")
)

// WrongPINError is a wrong PIN with some tries left.
type WrongPINError struct{ Remaining int }

func (e WrongPINError) Error() string { return fmt.Sprintf("wrong PIN, %d tries left", e.Remaining) }

// LockedError means the PIN is locked until Until; no check was made.
type LockedError struct{ Until time.Time }

func (e LockedError) Error() string { return "PIN locked until " + e.Until.Format(time.RFC3339) }

// Params are the argon2id settings. They are stored with each hash, so they can be raised later
// without breaking older hashes.
type Params struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
}

// DefaultParams follow the OWASP minimum for argon2id (m=19 MiB, t=2, p=1).
var DefaultParams = Params{Memory: 19 * 1024, Time: 2, Threads: 1}

func (p Params) String() string { return fmt.Sprintf("m=%d,t=%d,p=%d", p.Memory, p.Time, p.Threads) }

func parseParams(s string) (Params, error) {
	var p Params
	var threads uint
	if _, err := fmt.Sscanf(s, "m=%d,t=%d,p=%d", &p.Memory, &p.Time, &threads); err != nil || threads == 0 || threads > 255 {
		return Params{}, fmt.Errorf("bad stored params %q", s)
	}
	p.Threads = uint8(threads)
	return p, nil
}

// Pepper computes the HMAC of a PIN. KMS in AWS; softkms locally.
type Pepper interface {
	MAC(ctx context.Context, msg []byte) ([]byte, error)
}

// Service stores and checks PINs.
type Service struct {
	Pool   *pgxpool.Pool
	Pepper Pepper
	Now    func() time.Time // for tests; defaults to time.Now

	keyID  string // which pepper key made new hashes; stored with each one
	params Params
	slots  chan struct{}
}

// New returns a Service. keyID names the pepper key (its ARN) and is stored with every hash.
func New(pool *pgxpool.Pool, pepper Pepper, keyID string, params Params) *Service {
	return &Service{Pool: pool, Pepper: pepper, Now: time.Now, keyID: keyID, params: params,
		slots: make(chan struct{}, parallelHashes)}
}

// IsSet reports whether the customer has a PIN.
func (s *Service) IsSet(ctx context.Context, sub string) (bool, error) {
	var set bool
	err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pins WHERE sub = $1)`, sub).Scan(&set)
	return set, err
}

// Set stores the first PIN. Changing it is a separate flow (it needs the old PIN).
func (s *Service) Set(ctx context.Context, sub, pin string) error {
	if err := check(pin); err != nil {
		return err
	}
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := s.derive(ctx, pin, salt, s.params)
	if err != nil {
		return err
	}
	tag, err := s.Pool.Exec(ctx, `
		INSERT INTO pins (sub, hash, salt, params, pepper_key_id, updated_at) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (sub) DO NOTHING`, sub, hash, salt, s.params.String(), s.keyID, s.Now())
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAlreadySet
	}
	return nil
}

// Verify checks a PIN. nil means right. WrongPINError and LockedError are the answers a customer
// can act on; anything else is a fault (and is never counted as a wrong PIN).
func (s *Service) Verify(ctx context.Context, sub, pin string) error {
	if len(pin) != 6 || !digits(pin) {
		return ErrInvalidPIN
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// the row lock makes parallel guesses take turns, so the strike count cannot be raced
	var (
		hash, salt  []byte
		params, key string
		failed      int
		lockedUntil *time.Time
	)
	err = tx.QueryRow(ctx, `SELECT hash, salt, params, pepper_key_id, failed_count, locked_until
		FROM pins WHERE sub = $1 FOR UPDATE`, sub).Scan(&hash, &salt, &params, &key, &failed, &lockedUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotSet
	}
	if err != nil {
		return err
	}
	now := s.Now()
	if lockedUntil != nil && lockedUntil.After(now) {
		return LockedError{Until: *lockedUntil}
	}
	if key != s.keyID {
		// pepper rotation (re-hash on the next right PIN) is not built yet; fail loudly, never guess
		return fmt.Errorf("PIN was made with pepper key %q, this service uses %q", key, s.keyID)
	}
	p, err := parseParams(params)
	if err != nil {
		return err
	}
	got, err := s.derive(ctx, pin, salt, p)
	if err != nil {
		return err
	}

	if subtle.ConstantTimeCompare(got, hash) == 1 {
		_, err = tx.Exec(ctx, `UPDATE pins SET failed_count = 0, locked_until = NULL WHERE sub = $1`, sub)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	failed++
	var result error = WrongPINError{Remaining: MaxFailures - failed}
	if failed >= MaxFailures {
		until := now.Add(LockFor)
		_, err = tx.Exec(ctx, `UPDATE pins SET failed_count = 0, locked_until = $2 WHERE sub = $1`, sub, until)
		result = LockedError{Until: until}
	} else {
		_, err = tx.Exec(ctx, `UPDATE pins SET failed_count = $2 WHERE sub = $1`, sub, failed)
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return result
}

// derive is argon2id(HMAC_KMS(pepper, pin), salt).
func (s *Service) derive(ctx context.Context, pin string, salt []byte, p Params) ([]byte, error) {
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	mac, err := s.Pepper.MAC(ctx, []byte(pin))
	if err != nil {
		return nil, err
	}
	return argon2.IDKey(mac, salt, p.Time, p.Memory, p.Threads, hashSize), nil
}

func check(pin string) error {
	if len(pin) != 6 || !digits(pin) {
		return ErrInvalidPIN
	}
	if weak(pin) {
		return ErrWeakPIN
	}
	return nil
}

// digits accepts ASCII 0-9 only (unicode digits would pass unicode.IsDigit).
func digits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// weak: one repeated digit (111111) or a run going up or down (123456, 654321).
func weak(pin string) bool {
	same, up, down := true, true, true
	for i := 1; i < len(pin); i++ {
		d := int(pin[i]) - int(pin[i-1])
		same = same && d == 0
		up = up && d == 1
		down = down && d == -1
	}
	return same || up || down
}
