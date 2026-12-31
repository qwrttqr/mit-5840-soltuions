package kvsrv

import (
	"log"
	"sync"

	"6.5840/kvsrv1/rpc"
	"6.5840/labrpc"
	"6.5840/tester1"
)

const Debug = false

func DPrintf(format string, a ...interface{}) (n int, err error) {
	if Debug {
		log.Printf(format, a...)
	}
	return
}

type VersionedValue struct {
	value   string
	version rpc.Tversion
}

type KVServer struct {
	mu      sync.RWMutex
	storage map[string]VersionedValue
}

func MakeKVServer() *KVServer {
	kv := &KVServer{
		storage: make(map[string]VersionedValue),
	}
	return kv
}

// Get returns the value and version for args.Key, if args.Key
// exists. Otherwise, Get returns ErrNoKey.
func (kv *KVServer) Get(args *rpc.GetArgs, reply *rpc.GetReply) {
	key := args.Key
	kv.mu.RLock()
	defer kv.mu.RUnlock()
	v, ok := kv.storage[key]
	if !ok {
		reply.Err = rpc.ErrNoKey
		return
	}
	reply.Value = v.value
	reply.Version = v.version
	reply.Err = rpc.OK
}

// Update the value for a key if args.Version matches the version of
// the key on the server. If versions don't match, return ErrVersion.
// If the key doesn't exist, Put installs the value if the
// args.Version is 0, and returns ErrNoKey otherwise.
func (kv *KVServer) Put(args *rpc.PutArgs, reply *rpc.PutReply) {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	storedValue, ok := kv.storage[args.Key]
	if !ok && args.Version != 0 {
		reply.Err = rpc.ErrNoKey
		return
	}
	if args.Version == 0 && !ok {
		kv.storage[args.Key] = VersionedValue{value: args.Value, version: 1}
		reply.Err = rpc.OK
		return
	}

	if storedValue.version != args.Version {
		reply.Err = rpc.ErrVersion
		return
	} else {
		kv.storage[args.Key] = VersionedValue{value: args.Value, version: storedValue.version + 1}
		reply.Err = rpc.OK
		return
	}
}

// You can ignore all arguments; they are for replicated KVservers
func StartKVServer(tc *tester.TesterClnt, ends []*labrpc.ClientEnd, gid tester.Tgid, srv int, persister *tester.Persister) []any {
	kv := MakeKVServer()
	return []any{kv}
}
