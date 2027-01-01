package lock

import (
	"time"

	"6.5840/kvsrv1/rpc"
	"6.5840/kvtest1"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck   kvtest.IKVClerk
	name string
	id   string
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// This interface supports multiple locks by means of the
// lockname argument; locks with different names should be
// independent.
func MakeLock(ck kvtest.IKVClerk, lockname string) *Lock {
	lk := &Lock{ck: ck, name: lockname, id: kvtest.RandValue(8)}
	return lk
}

func (lk *Lock) Acquire() {
	for {
		val, ver, err := lk.ck.Get(lk.name)
		// released lock
		if err == rpc.ErrNoKey || val == "" {
			if lk.ck.Put(lk.name, lk.id, ver) == rpc.OK {
				return
			}
		} else if val == lk.id {
			// means we already acquired such lock
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (lk *Lock) Release() {
	val, ver, err := lk.ck.Get(lk.name)
	if err == rpc.ErrNoKey || val == "" {
		// already released
		return
	} else if val == lk.id {
		// release its own lock
		lk.ck.Put(lk.name, "", ver)
		return
	}
	time.Sleep(100 * time.Millisecond)
}
