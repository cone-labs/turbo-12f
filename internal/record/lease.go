package record

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/cone-labs/turbo-12f/internal/db"
)

var leaseTTL = 60 * time.Second

const (
	LockWaitFor               = 10 * time.Second
	Forever     time.Duration = -1

	activityTTL   = 30 * time.Second
	activityPoll  = 100 * time.Millisecond
	drainLease    = "home:activity-drain"
	activityNames = "activity:"
)

var ErrBusy = db.ErrLeaseHeld

type leaseLostError struct {
	name string
	err  error
}

func (e *leaseLostError) Error() string {
	msg := "another t12 command took over the lock " + e.name + " while this one held it; this one stopped without writing more. Run it again to resume"
	if e.err.Error() != db.ErrLeaseLost.Error() {
		msg += ": " + e.err.Error()
	}
	return msg
}

func (e *leaseLostError) Unwrap() error { return e.err }

func Within(inner, outer context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(inner)
	stop := context.AfterFunc(outer, func() { cancel(context.Cause(outer)) })
	return ctx, func() {
		stop()
		cancel(nil)
	}
}

func (h Home) WithLease(name string, ttl, wait time.Duration, fn func(ctx context.Context) error) error {
	ctx := h.ctx()
	var deadline time.Time
	if wait > 0 {
		deadline = time.Now().Add(wait)
	}
	for {
		ran := false
		err := h.DB.WithLease(ctx, name, ttl, false, func(ctx context.Context, _ *db.Lease) error {
			ran = true
			return fn(ctx)
		})
		if ran && errors.Is(err, db.ErrLeaseLost) {
			var lost *leaseLostError
			if !errors.As(err, &lost) {
				err = &leaseLostError{name: name, err: err}
			}
		}
		if ran || !errors.Is(err, db.ErrLeaseHeld) || wait == 0 || (wait > 0 && time.Now().After(deadline)) {
			return err
		}
		time.Sleep(activityPoll/2 + time.Duration(rand.Int64N(int64(activityPoll))))
	}
}

const leaseViewTTL = 3 * time.Second

func (h Home) LeaseHeld(name string) bool {
	if h.shouldCacheEvents {
		names, err := h.DB.LiveLeaseNames(h.ctx(), leaseViewTTL)
		_, held := names[name]
		return err == nil && held
	}
	_, ok, err := h.DB.LeaseHolder(h.ctx(), name)
	return err == nil && ok
}

func (h Home) Lock(name string, fn func(ctx context.Context) error) error {
	return h.lock(name, LockWaitFor, fn)
}

func (h Home) LockWait(name string, fn func(ctx context.Context) error) error {
	return h.lock(name, Forever, fn)
}

func (h Home) IsLocked(name string) bool {
	if h.DB == nil || checkID("lock", name) != nil {
		return false
	}
	return h.LeaseHeld("home:" + name)
}

func (h Home) lock(name string, wait time.Duration, fn func(ctx context.Context) error) error {
	if err := checkID("lock", name); err != nil {
		return err
	}
	err := h.WithLease("home:"+name, leaseTTL, wait, fn)
	if errors.Is(err, db.ErrLeaseHeld) {
		return fmt.Errorf("%s is held by another t12 command", name)
	}
	return err
}

type RequestLock string

const (
	LockContext  RequestLock = "context"
	LockAsk      RequestLock = "ask"
	LockConfirm  RequestLock = "confirm"
	LockRun      RequestLock = "run"
	LockRunMerge RequestLock = "run-merge"
	LockRelease  RequestLock = "release"
)

func (l RequestLock) Name(req string) string { return string(l) + "-" + req }

func (l RequestLock) lease(req string) string { return "req:" + string(l) + ":" + req }

func (h Home) LockRequest(kind RequestLock, req string, fn func(ctx context.Context) error) error {
	if err := checkID("request", req); err != nil {
		return err
	}
	err := h.WithLease(kind.lease(req), leaseTTL, LockWaitFor, fn)
	if errors.Is(err, db.ErrLeaseHeld) {
		return fmt.Errorf("%s is held by another t12 command", kind.Name(req))
	}
	return err
}

func (h Home) LockRequests(kinds []RequestLock, req string, fn func(ctx context.Context) error) error {
	if len(kinds) == 0 {
		return errors.New("LockRequests needs at least one lock")
	}
	return h.LockRequest(kinds[0], req, func(outer context.Context) error {
		if len(kinds) == 1 {
			return fn(outer)
		}
		return h.LockRequests(kinds[1:], req, func(inner context.Context) error {
			ctx, stop := Within(inner, outer)
			defer stop()
			return fn(ctx)
		})
	})
}

func (h Home) RequestLocked(kind RequestLock, req string) bool {
	if h.DB == nil || checkID("request", req) != nil {
		return false
	}
	return h.LeaseHeld(kind.lease(req))
}

func (h Home) RequestLockedAny(kinds []RequestLock, req string) bool {
	if h.DB == nil || len(kinds) == 0 || checkID("request", req) != nil {
		return false
	}
	if h.shouldCacheEvents {
		for _, k := range kinds {
			if h.LeaseHeld(k.lease(req)) {
				return true
			}
		}
		return false
	}
	names := make(db.TextArray, len(kinds))
	for i, k := range kinds {
		names[i] = k.lease(req)
	}
	res, err := h.DB.Query(h.ctx(), `SELECT 1 FROM leases WHERE name = ANY($1::text[]) AND expires_at > now() LIMIT 1`, names)
	return err == nil && res.Len() > 0
}

func (h Home) RequestLockProbe() func(kind RequestLock, req string) bool {
	live := map[string]bool{}
	if h.DB != nil && h.shouldCacheEvents {
		if names, err := h.DB.LiveLeaseNames(h.ctx(), leaseViewTTL); err == nil {
			return func(kind RequestLock, req string) bool { _, ok := names[kind.lease(req)]; return ok }
		}
	} else if h.DB != nil {
		if leases, err := h.DB.LeasesWithPrefix(h.ctx(), "req:"); err == nil {
			for _, l := range leases {
				live[l.Name] = true
			}
		}
	}
	return func(kind RequestLock, req string) bool { return live[kind.lease(req)] }
}

func (h Home) hold(l *db.Lease) func() error {
	stop, done := make(chan struct{}), make(chan struct{})
	var lost error
	go func() {
		defer close(done)
		tick := time.NewTicker(l.TTL / 3)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if err := l.Renew(h.ctx()); errors.Is(err, db.ErrLeaseLost) {
					lost = err
					return
				}
			}
		}
	}()
	return sync.OnceValue(func() error {
		close(stop)
		<-done
		rel, cancel := context.WithTimeout(h.ctx(), 10*time.Second)
		defer cancel()
		_ = l.Release(rel)
		return lost
	})
}

func (h Home) acquireActivity() (func() error, error) {
	owner := db.NewOwner("activity")
	for {
		l, err := h.DB.AcquireLease(h.ctx(), activityNames+owner, owner, activityTTL)
		if err != nil {
			return nil, err
		}
		if _, draining, err := h.DB.LeaseHolder(h.ctx(), drainLease); err != nil {
			_ = l.Release(h.ctx())
			return nil, err
		} else if !draining {
			return h.hold(l), nil
		}
		_ = l.Release(h.ctx())
		time.Sleep(activityPoll)
	}
}

func (h Home) AcquireActivity() (func() error, error) {
	return h.acquireActivity()
}

func (h Home) WithActivity(fn func() error) (err error) {
	release, err := h.acquireActivity()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, release()) }()
	return fn()
}

func (h Home) TryExclusiveActivity() (release func() error, busy bool, err error) {
	owner := db.NewOwner("drain")
	l, err := h.DB.AcquireLease(h.ctx(), drainLease, owner, leaseTTL)
	if errors.Is(err, db.ErrLeaseHeld) {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	users, err := h.DB.LeasesWithPrefix(h.ctx(), activityNames)
	if err != nil || len(users) > 0 {
		_ = l.Release(h.ctx())
		return nil, err == nil, err
	}
	return h.hold(l), false, nil
}

func (h Home) HoldLease(name string, ttl, wait time.Duration) (release func() error, err error) {
	owner := db.NewOwner("hold")
	var deadline time.Time
	if wait > 0 {
		deadline = time.Now().Add(wait)
	}
	for {
		l, err := h.DB.AcquireLease(h.ctx(), name, owner, ttl)
		if err == nil {
			return h.hold(l), nil
		}
		if !errors.Is(err, db.ErrLeaseHeld) || wait == 0 || (wait > 0 && time.Now().After(deadline)) {
			return nil, err
		}
		time.Sleep(activityPoll/2 + time.Duration(rand.Int64N(int64(activityPoll))))
	}
}

func ReleaseInto(errp *error, release func() error) {
	if rerr := release(); rerr != nil {
		*errp = errors.Join(*errp, rerr)
	}
}
