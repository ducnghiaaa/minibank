package pin

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	platformdb "github.com/ducnghiaaa/minibank/internal/platform/db"
	"github.com/ducnghiaaa/minibank/internal/platform/dbtest"
	"github.com/ducnghiaaa/minibank/services/security/internal/softkms"
	"github.com/ducnghiaaa/minibank/services/security/migrations"
)

// cheap argon2 so the suite stays fast; production uses DefaultParams
var testParams = Params{Memory: 64, Time: 1, Threads: 1}

type fixture struct {
	svc  *Service
	pool *pgxpool.Pool
	now  time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := dbtest.New(t)
	if err := platformdb.Migrate(context.Background(), pool, migrations.FS); err != nil {
		t.Fatal(err)
	}
	keys, err := softkms.New()
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{pool: pool, now: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}
	f.svc = New(pool, keys, "pepper-1", testParams)
	f.svc.Now = func() time.Time { return f.now }
	return f
}

func TestSetThenVerify(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	if set, _ := f.svc.IsSet(ctx, "u1"); set {
		t.Fatal("a new customer has a PIN")
	}
	if err := f.svc.Set(ctx, "u1", "483920"); err != nil {
		t.Fatal(err)
	}
	if set, _ := f.svc.IsSet(ctx, "u1"); !set {
		t.Error("PIN not set after Set")
	}
	if err := f.svc.Verify(ctx, "u1", "483920"); err != nil {
		t.Errorf("right PIN: %v", err)
	}
}

func TestSetOnlyOnce(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	if err := f.svc.Set(ctx, "u1", "483920"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Set(ctx, "u1", "902817"); !errors.Is(err, ErrAlreadySet) {
		t.Errorf("second Set = %v, want ErrAlreadySet", err)
	}
	if err := f.svc.Verify(ctx, "u1", "483920"); err != nil {
		t.Errorf("the first PIN must still work: %v", err)
	}
}

func TestVerifyWithoutPIN(t *testing.T) {
	f := newFixture(t)
	if err := f.svc.Verify(context.Background(), "nobody", "483920"); !errors.Is(err, ErrNotSet) {
		t.Errorf("err = %v, want ErrNotSet", err)
	}
}

func TestPINFormat(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	for _, bad := range []string{"", "12345", "1234567", "12345a", "١٢٣٤٥٦", " 48392"} {
		if err := f.svc.Set(ctx, "u1", bad); !errors.Is(err, ErrInvalidPIN) {
			t.Errorf("Set(%q) = %v, want ErrInvalidPIN", bad, err)
		}
	}
	for _, weak := range []string{"000000", "111111", "123456", "654321", "234567", "987654"} {
		if err := f.svc.Set(ctx, "u1", weak); !errors.Is(err, ErrWeakPIN) {
			t.Errorf("Set(%q) = %v, want ErrWeakPIN", weak, err)
		}
	}
	if err := f.svc.Set(ctx, "u1", "135790"); err != nil {
		t.Errorf("Set(135790) = %v", err)
	}
}

func wrong(err error) (WrongPINError, bool) {
	var w WrongPINError
	return w, errors.As(err, &w)
}

func TestFiveWrongPINsLockForFifteenMinutes(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	if err := f.svc.Set(ctx, "u1", "483920"); err != nil {
		t.Fatal(err)
	}
	for want := 4; want >= 1; want-- {
		w, ok := wrong(f.svc.Verify(ctx, "u1", "111222"))
		if !ok || w.Remaining != want {
			t.Fatalf("remaining = %d (%v), want %d", w.Remaining, ok, want)
		}
	}
	var locked LockedError
	if err := f.svc.Verify(ctx, "u1", "111222"); !errors.As(err, &locked) {
		t.Fatalf("fifth wrong PIN = %v, want LockedError", err)
	}
	if !locked.Until.Equal(f.now.Add(15 * time.Minute)) {
		t.Errorf("locked until %v", locked.Until)
	}
	// even the right PIN is refused while locked, and a refusal is not another strike
	if err := f.svc.Verify(ctx, "u1", "483920"); !errors.As(err, &locked) {
		t.Errorf("right PIN while locked = %v, want LockedError", err)
	}
	f.now = f.now.Add(15*time.Minute + time.Second)
	if err := f.svc.Verify(ctx, "u1", "483920"); err != nil {
		t.Errorf("right PIN after the lock: %v", err)
	}
}

func TestRightPINClearsTheStrikes(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	_ = f.svc.Set(ctx, "u1", "483920")
	for range 4 {
		_ = f.svc.Verify(ctx, "u1", "111222")
	}
	if err := f.svc.Verify(ctx, "u1", "483920"); err != nil {
		t.Fatal(err)
	}
	if w, ok := wrong(f.svc.Verify(ctx, "u1", "111222")); !ok || w.Remaining != 4 {
		t.Errorf("after success remaining = %d, want 4", w.Remaining)
	}
}

// Parallel guesses must not get past the limit: the row lock makes them take turns.
func TestParallelGuessesCannotBeatTheLimit(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	_ = f.svc.Set(ctx, "u1", "483920")
	var wg sync.WaitGroup
	var mu sync.Mutex
	wrongs := 0
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok := wrong(f.svc.Verify(ctx, "u1", "111222")); ok {
				mu.Lock()
				wrongs++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wrongs != 4 {
		t.Errorf("%d guesses were answered 'wrong', want 4 (the fifth locks)", wrongs)
	}
}

func TestStoredHashIsSaltedAndPeppered(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	_ = f.svc.Set(ctx, "u1", "483920")
	_ = f.svc.Set(ctx, "u2", "483920")
	var h1, h2, salt1 []byte
	var params, key string
	if err := f.pool.QueryRow(ctx, `SELECT hash, salt, params, pepper_key_id FROM pins WHERE sub='u1'`).Scan(&h1, &salt1, &params, &key); err != nil {
		t.Fatal(err)
	}
	_ = f.pool.QueryRow(ctx, `SELECT hash FROM pins WHERE sub='u2'`).Scan(&h2)
	if string(h1) == string(h2) {
		t.Error("two customers with the same PIN have the same hash (no salt)")
	}
	if len(salt1) != 16 || key != "pepper-1" || params != testParams.String() {
		t.Errorf("salt %d bytes, key %q, params %q", len(salt1), key, params)
	}
	// a copy of the table is useless without the KMS key: same rows, other key, PIN no longer matches
	other, _ := softkms.New()
	stolen := New(f.pool, other, "pepper-1", testParams)
	if err := stolen.Verify(ctx, "u1", "483920"); err == nil {
		t.Error("the right PIN matched with a different pepper key")
	}
}

func TestPepperFailureIsNotAStrike(t *testing.T) {
	f, ctx := newFixture(t), context.Background()
	_ = f.svc.Set(ctx, "u1", "483920")
	f.svc.Pepper = failing{}
	if err := f.svc.Verify(ctx, "u1", "483920"); err == nil {
		t.Fatal("expected an error")
	} else if _, ok := wrong(err); ok {
		t.Error("a KMS outage was reported as a wrong PIN")
	}
	var n int
	_ = f.pool.QueryRow(ctx, `SELECT failed_count FROM pins WHERE sub='u1'`).Scan(&n)
	if n != 0 {
		t.Errorf("failed_count = %d after a KMS outage", n)
	}
}

type failing struct{}

func (failing) MAC(context.Context, []byte) ([]byte, error) { return nil, errors.New("kms down") }
