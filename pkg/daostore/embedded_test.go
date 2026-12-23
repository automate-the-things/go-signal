package daostore

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	signalerrors "github.com/jeremyhahn/go-signal/pkg/errors"

	"github.com/jeremyhahn/go-qrdb/pkg/dao"
	"github.com/jeremyhahn/go-qrdb/pkg/engine"
	"github.com/jeremyhahn/go-qrdb/pkg/index"
	"github.com/jeremyhahn/go-qrdb/pkg/kvstore"
	"github.com/jeremyhahn/go-qrdb/pkg/storage"
	"github.com/jeremyhahn/go-qrdb/pkg/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Custom storage stubs for dead-code branch coverage
// ---------------------------------------------------------------------------

// failIter is a storage.Iterator that reports a fixed error and yields no keys.
type failIter struct{ err error }

func (f *failIter) SeekToFirst() bool  { return false }
func (f *failIter) SeekToLast() bool   { return false }
func (f *failIter) Seek(_ []byte) bool { return false }
func (f *failIter) Next() bool         { return false }
func (f *failIter) Prev() bool         { return false }
func (f *failIter) Valid() bool        { return false }
func (f *failIter) Key() []byte        { return nil }
func (f *failIter) Value() []byte      { return nil }
func (f *failIter) Error() error       { return f.err }
func (f *failIter) Close() error       { return nil }

// outOfBoundsIter is a storage.Iterator that yields exactly one key which is
// outside any reasonable prefix.  It simulates a storage implementation that
// does not honour the UpperBound hint, exposing the defensive break in Scan.
type outOfBoundsIter struct {
	key  []byte
	done bool
}

func (o *outOfBoundsIter) SeekToFirst() bool  { o.done = false; return true }
func (o *outOfBoundsIter) SeekToLast() bool   { o.done = false; return true }
func (o *outOfBoundsIter) Seek(_ []byte) bool { o.done = false; return true }
func (o *outOfBoundsIter) Next() bool         { o.done = true; return false }
func (o *outOfBoundsIter) Prev() bool         { return false }
func (o *outOfBoundsIter) Valid() bool        { return !o.done }
func (o *outOfBoundsIter) Key() []byte        { return o.key }
func (o *outOfBoundsIter) Value() []byte      { return nil }
func (o *outOfBoundsIter) Error() error       { return nil }
func (o *outOfBoundsIter) Close() error       { return nil }

// outOfBoundsStorage wraps MemoryStorage but always hands out an outOfBoundsIter,
// simulating a backend that returns keys outside the requested prefix range.
type outOfBoundsStorage struct {
	*memory.MemoryStorage
	outsideKey []byte
}

func (s *outOfBoundsStorage) NewIterator(_ *storage.IteratorOptions) storage.Iterator {
	return &outOfBoundsIter{key: s.outsideKey}
}

// countingStorage wraps MemoryStorage and returns a failIter for every
// NewIterator call after the first n successful ones.  This lets the
// backfill during index registration succeed (call 1) while making the
// subsequent StoragePebbleIndex.Get call fail (call 2), covering the
// non-"not found" error path in QueryIndex.
type countingStorage struct {
	*memory.MemoryStorage
	n    int32
	cnt  atomic.Int32
	ferr error
}

func (s *countingStorage) NewIterator(opts *storage.IteratorOptions) storage.Iterator {
	if s.cnt.Add(1) > s.n {
		return &failIter{err: s.ferr}
	}
	return s.MemoryStorage.NewIterator(opts)
}

// Compile-time interface checks.
var _ storage.Iterator = (*failIter)(nil)
var _ storage.Iterator = (*outOfBoundsIter)(nil)
var _ storage.Storage = (*outOfBoundsStorage)(nil)
var _ storage.Storage = (*countingStorage)(nil)

// newTestAdapter returns an engineKVStoreAdapter backed by an in-memory
// storage backend.  All operations are fully in-process and do not touch disk.
func newTestAdapter(t *testing.T) *engineKVStoreAdapter {
	t.Helper()
	stg := memory.NewStorage()
	t.Cleanup(func() { _ = stg.Close() })
	eng := engine.NewKVEngine(stg)
	return &engineKVStoreAdapter{stg: stg, engine: eng}
}

// -- hasBytePrefix --

func TestHasBytePrefix_EmptyPrefixAlwaysTrue(t *testing.T) {
	assert.True(t, hasBytePrefix([]byte("anything"), []byte{}))
	assert.True(t, hasBytePrefix([]byte{}, []byte{}))
}

func TestHasBytePrefix_PrefixLongerThanB(t *testing.T) {
	assert.False(t, hasBytePrefix([]byte("ab"), []byte("abc")))
	assert.False(t, hasBytePrefix([]byte{}, []byte{0x01}))
}

func TestHasBytePrefix_ExactMatch(t *testing.T) {
	assert.True(t, hasBytePrefix([]byte("foo"), []byte("foo")))
}

func TestHasBytePrefix_PrefixMatch(t *testing.T) {
	assert.True(t, hasBytePrefix([]byte("foobar"), []byte("foo")))
}

func TestHasBytePrefix_MismatchAtFirstByte(t *testing.T) {
	assert.False(t, hasBytePrefix([]byte("bar"), []byte("foo")))
}

func TestHasBytePrefix_MismatchInMiddle(t *testing.T) {
	assert.False(t, hasBytePrefix([]byte("fox"), []byte("foo")))
}

// -- incrementPrefixBytes --

func TestIncrementPrefixBytes_Normal(t *testing.T) {
	got := incrementPrefixBytes([]byte("abc"))
	// 'c' == 0x63, incremented to 0x64 == 'd'
	assert.Equal(t, []byte("abd"), got)
}

func TestIncrementPrefixBytes_LastByteMaxFF(t *testing.T) {
	// [0x61, 0xff] → [0x62, 0x00]: 0xff rolls over and carries into 'a'→'b'
	got := incrementPrefixBytes([]byte{0x61, 0xff})
	assert.Equal(t, []byte{0x62, 0x00}, got)
}

func TestIncrementPrefixBytes_AllFF(t *testing.T) {
	// All 0xff: all bytes roll to 0x00 and a trailing 0x00 is appended.
	got := incrementPrefixBytes([]byte{0xff, 0xff})
	assert.Equal(t, []byte{0x00, 0x00, 0x00}, got)
}

func TestIncrementPrefixBytes_Empty(t *testing.T) {
	// Empty slice: loop does not run, append produces [0x00].
	got := incrementPrefixBytes([]byte{})
	assert.Equal(t, []byte{0x00}, got)
}

func TestIncrementPrefixBytes_SingleByte(t *testing.T) {
	got := incrementPrefixBytes([]byte{0x01})
	assert.Equal(t, []byte{0x02}, got)
}

func TestIncrementPrefixBytes_DoesNotMutateInput(t *testing.T) {
	in := []byte{0x41, 0x42}
	out := incrementPrefixBytes(in)
	assert.Equal(t, []byte{0x41, 0x42}, in, "input must not be mutated")
	assert.Equal(t, []byte{0x41, 0x43}, out)
}

// -- engineKVStoreAdapter: Put / Get --

func TestEngineKVStoreAdapter_PutGet_Roundtrip(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()

	require.NoError(t, a.Put(ctx, "messages/1", []byte(`{"id":1}`)))

	val, err := a.Get(ctx, "messages/1")
	require.NoError(t, err)
	assert.Equal(t, []byte(`{"id":1}`), val)
}

func TestEngineKVStoreAdapter_Get_MissingKeyReturnsNil(t *testing.T) {
	a := newTestAdapter(t)
	val, err := a.Get(context.Background(), "messages/999")
	require.NoError(t, err)
	assert.Nil(t, val)
}

func TestEngineKVStoreAdapter_Put_Overwrite(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "k", []byte("v1")))
	require.NoError(t, a.Put(ctx, "k", []byte("v2")))
	val, err := a.Get(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, []byte("v2"), val)
}

// -- engineKVStoreAdapter: Delete --

func TestEngineKVStoreAdapter_Delete_RemovesKey(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "messages/del", []byte("bye")))
	require.NoError(t, a.Delete(ctx, "messages/del"))

	val, err := a.Get(ctx, "messages/del")
	require.NoError(t, err)
	assert.Nil(t, val)
}

func TestEngineKVStoreAdapter_Delete_NonExistentKeyNoError(t *testing.T) {
	a := newTestAdapter(t)
	// Deleting a key that doesn't exist must not return an error.
	err := a.Delete(context.Background(), "messages/ghost")
	require.NoError(t, err)
}

// -- engineKVStoreAdapter: Scan --

func TestEngineKVStoreAdapter_Scan_WithPrefix(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "msgs/1", []byte("a")))
	require.NoError(t, a.Put(ctx, "msgs/2", []byte("b")))
	require.NoError(t, a.Put(ctx, "other/1", []byte("c")))

	visited := map[string]bool{}
	err := a.Scan(ctx, "msgs/", func(key string, _ []byte) error {
		visited[key] = true
		return nil
	})
	require.NoError(t, err)
	assert.Len(t, visited, 2)
	assert.True(t, visited["msgs/1"])
	assert.True(t, visited["msgs/2"])
}

func TestEngineKVStoreAdapter_Scan_EmptyPrefix(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "k1", []byte("v1")))
	require.NoError(t, a.Put(ctx, "k2", []byte("v2")))

	count := 0
	err := a.Scan(ctx, "", func(_ string, _ []byte) error {
		count++
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 2, count)
}

func TestEngineKVStoreAdapter_Scan_FnError(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "x/1", []byte("v")))

	fnErr := errors.New("stop")
	err := a.Scan(ctx, "x/", func(_ string, _ []byte) error { return fnErr })
	require.Error(t, err)
	assert.Equal(t, "stop", err.Error())
}

func TestEngineKVStoreAdapter_Scan_OutOfBoundsTriggerBreak(t *testing.T) {
	// outOfBoundsStorage returns a key that lies outside any prefix so that
	// the defensive break on line 66-67 of embedded.go is exercised.
	stg := &outOfBoundsStorage{
		MemoryStorage: memory.NewStorage(),
		outsideKey:    []byte("zzz/outside"),
	}
	t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
	eng := engine.NewKVEngine(stg)
	a := &engineKVStoreAdapter{stg: stg, engine: eng}

	called := false
	err := a.Scan(context.Background(), "msgs/", func(_ string, _ []byte) error {
		called = true
		return nil
	})
	require.NoError(t, err)
	// fn must not be called because the only key is outside the prefix.
	assert.False(t, called)
}

// -- engineKVStoreAdapter: List --

func TestEngineKVStoreAdapter_List_WithPrefix(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "p/a", []byte("1")))
	require.NoError(t, a.Put(ctx, "p/b", []byte("2")))
	require.NoError(t, a.Put(ctx, "q/a", []byte("3")))

	keys, err := a.List(ctx, "p/")
	require.NoError(t, err)
	assert.Len(t, keys, 2)
}

func TestEngineKVStoreAdapter_List_Empty(t *testing.T) {
	a := newTestAdapter(t)
	keys, err := a.List(context.Background(), "nothing/")
	require.NoError(t, err)
	assert.Empty(t, keys)
}

// -- engineKVStoreAdapter: Exists --

func TestEngineKVStoreAdapter_Exists_True(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.Put(ctx, "ek", []byte("ev")))

	ok, err := a.Exists(ctx, "ek")
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestEngineKVStoreAdapter_Exists_False(t *testing.T) {
	a := newTestAdapter(t)
	ok, err := a.Exists(context.Background(), "nope")
	require.NoError(t, err)
	assert.False(t, ok)
}

// -- engineKVStoreAdapter: RegisterEntityIndexes --

func TestEngineKVStoreAdapter_RegisterEntityIndexes_Empty(t *testing.T) {
	a := newTestAdapter(t)
	err := a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{})
	require.NoError(t, err)
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_WithIndexes(t *testing.T) {
	a := newTestAdapter(t)
	indexes := []kvstore.EntityIndex{
		{FieldName: "ConversationID", JSONFieldName: "conversationId"},
		{FieldName: "Timestamp", JSONFieldName: "timestamp"},
	}
	err := a.RegisterEntityIndexes("messages", indexes)
	require.NoError(t, err)
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_UniqueIndex(t *testing.T) {
	a := newTestAdapter(t)
	indexes := []kvstore.EntityIndex{
		{FieldName: "UUID", JSONFieldName: "uuid", Unique: true},
	}
	err := a.RegisterEntityIndexes("contacts", indexes)
	require.NoError(t, err)
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_CompoundIndex(t *testing.T) {
	a := newTestAdapter(t)
	indexes := []kvstore.EntityIndex{
		{
			FieldNames:     []string{"QueueType", "Status"},
			JSONFieldNames: []string{"queueType", "status"},
		},
	}
	err := a.RegisterEntityIndexes("jobs", indexes)
	require.NoError(t, err)
}

// -- numeric indexes --

var timestampIndex = kvstore.EntityIndex{FieldName: "Timestamp", JSONFieldName: "timestamp", Numeric: true}

func putTimestamp(t *testing.T, store kvstore.KVStore, id string, ts int64) {
	t.Helper()
	require.NoError(t, store.Put(context.Background(), "messages/"+id, fmt.Appendf(nil, `{"timestamp":%d}`, ts)))
}

func scannedKeys(t *testing.T, store kvstore.KVStore, start, end []byte) []string {
	t.Helper()
	entries, err := store.ScanIndex(context.Background(), "messages.Timestamp", start, end)
	require.NoError(t, err)
	var keys []string
	for _, group := range entries {
		for _, key := range group {
			keys = append(keys, string(key))
		}
	}
	return keys
}

func openEmbedded(t *testing.T, dir string) *engineKVStoreAdapter {
	t.Helper()
	store, err := NewEmbeddedKVStore(dir)
	require.NoError(t, err)
	a := store.(*engineKVStoreAdapter)
	t.Cleanup(func() {
		if a.stg != nil {
			_ = a.Close()
		}
	})
	return a
}

func TestEmbeddedKVStore_NumericIndexScansInNumericOrder(t *testing.T) {
	store := openEmbedded(t, t.TempDir())
	putTimestamp(t, store, "1", 9) // backfilled
	require.NoError(t, store.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}))
	putTimestamp(t, store, "2", 100)
	putTimestamp(t, store, "3", 2000)
	putTimestamp(t, store, "4", -5)

	assert.ElementsMatch(t, []string{"messages/1", "messages/2", "messages/4"}, scannedKeys(t, store, nil, []byte("2000")))
	assert.ElementsMatch(t, []string{"messages/2", "messages/3"}, scannedKeys(t, store, []byte("10"), nil))

	keys, err := store.QueryIndex(context.Background(), "messages.Timestamp", []byte("100"))
	require.NoError(t, err)
	assert.Equal(t, [][]byte{[]byte("messages/2")}, keys)

	// An overwrite and a delete retract the old entries.
	putTimestamp(t, store, "2", 5000)
	require.NoError(t, store.Delete(context.Background(), "messages/1"))
	assert.ElementsMatch(t, []string{"messages/4"}, scannedKeys(t, store, nil, []byte("2000")))
}

func TestEmbeddedKVStore_NumericIndexReplacesStoredTextIndex(t *testing.T) {
	dir := t.TempDir()
	store := openEmbedded(t, dir)
	text := timestampIndex
	text.Numeric = false
	require.NoError(t, store.RegisterEntityIndexes("messages", []kvstore.EntityIndex{text}))
	putTimestamp(t, store, "1", 9)
	putTimestamp(t, store, "2", 1000)
	require.NoError(t, store.Close())
	store.stg = nil

	reopened := openEmbedded(t, dir)
	require.NoError(t, reopened.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}))
	assert.Equal(t, []string{"messages/1"}, scannedKeys(t, reopened, nil, []byte("1000")))
	assert.ElementsMatch(t, []string{"messages/1", "messages/2"}, scannedKeys(t, reopened, nil, nil))
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericIsIdempotent(t *testing.T) {
	a := newTestAdapter(t)
	for range 2 {
		require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}))
		putTimestamp(t, a, "1", 9)
	}
	assert.Equal(t, []string{"messages/1"}, scannedKeys(t, a, nil, nil))
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericUniqueConflictRollsBack(t *testing.T) {
	a := newTestAdapter(t)
	putTimestamp(t, a, "1", 9)
	putTimestamp(t, a, "2", 9)
	unique := kvstore.EntityIndex{FieldName: "Unique", JSONFieldName: "timestamp", Unique: true, Numeric: true}

	require.Error(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex, unique}))
	for _, name := range []string{"messages.Timestamp", "messages.Unique"} {
		_, err := a.ScanIndex(context.Background(), name, nil, nil)
		require.Error(t, err, "%s is still registered", name)
	}

	require.NoError(t, a.Delete(context.Background(), "messages/2"))
	require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex, unique}))
	require.Error(t, a.Put(context.Background(), "messages/2", []byte(`{"timestamp":9}`)))
	putTimestamp(t, a, "1", 10)
	putTimestamp(t, a, "2", 9)
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_TextFailureKeepsEarlierNumeric(t *testing.T) {
	a := newTestAdapter(t)
	require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}))
	putTimestamp(t, a, "1", 9)
	putTimestamp(t, a, "2", 9)

	added := kvstore.EntityIndex{FieldName: "Added", JSONFieldName: "timestamp", Numeric: true}
	text := kvstore.EntityIndex{FieldName: "Text", JSONFieldName: "timestamp", Unique: true}
	require.Error(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex, added, text}))

	_, err := a.ScanIndex(context.Background(), "messages.Added", nil, nil)
	require.Error(t, err)
	assert.Len(t, scannedKeys(t, a, nil, nil), 2)
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericStorageFault(t *testing.T) {
	stg := &countingStorage{MemoryStorage: memory.NewStorage(), ferr: errors.New("io: disk failure")}
	t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
	a := &engineKVStoreAdapter{stg: stg, engine: engine.NewKVEngine(stg)}
	stg.n = stg.cnt.Load()

	require.Error(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}))
}

func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericNameTooLong(t *testing.T) {
	a := newTestAdapter(t)
	long := timestampIndex
	long.FieldName = strings.Repeat("x", math.MaxUint16+1)
	require.Error(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{long}))
}

var keyIDIndex = kvstore.EntityIndex{FieldName: "KeyID", JSONFieldName: "key_id", Unique: true, Numeric: true}

func putKeyID(a *engineKVStoreAdapter, id, number string) error {
	return a.Put(context.Background(), "prekeys/"+id, []byte(`{"key_id":`+number+`}`))
}

func TestEngineKVStoreAdapter_NumericUniqueComparesNumbers(t *testing.T) {
	t.Run("stored records", func(t *testing.T) {
		a := newTestAdapter(t)
		require.NoError(t, putKeyID(a, "1", "9"))
		require.NoError(t, putKeyID(a, "2", "9.0"))

		var violation *index.UniqueViolationError
		require.ErrorAs(t, a.RegisterEntityIndexes("prekeys", []kvstore.EntityIndex{keyIDIndex}), &violation)
		_, err := a.ScanIndex(context.Background(), "prekeys.KeyID", nil, nil)
		require.Error(t, err, "the refused index is still registered")
	})

	t.Run("later writes", func(t *testing.T) {
		a := newTestAdapter(t)
		require.NoError(t, putKeyID(a, "1", "9"))
		require.NoError(t, a.RegisterEntityIndexes("prekeys", []kvstore.EntityIndex{keyIDIndex}))

		for _, spelling := range []string{"9", "9.0", "9e0", "90e-1"} {
			var violation *index.UniqueViolationError
			require.ErrorAs(t, putKeyID(a, "2", spelling), &violation, spelling)
		}
		exists, err := a.Exists(context.Background(), "prekeys/2")
		require.NoError(t, err)
		assert.False(t, exists, "a refused write is not stored")

		require.NoError(t, putKeyID(a, "1", "9.0"), "a record keeps its own number")
		require.NoError(t, putKeyID(a, "2", "10"))
		require.NoError(t, a.Put(context.Background(), "other/2", []byte(`{"key_id":9}`)), "outside the entity type")
	})

	t.Run("a second adapter over the engine", func(t *testing.T) {
		a := newTestAdapter(t)
		require.NoError(t, a.RegisterEntityIndexes("prekeys", []kvstore.EntityIndex{keyIDIndex}))
		require.NoError(t, putKeyID(a, "1", "9"))
		b := &engineKVStoreAdapter{stg: a.stg, engine: a.engine}
		require.Error(t, putKeyID(b, "2", "9.0"))
	})
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericOverTextIsRefused
// registers a numeric index over a text index of the same name that the same
// engine holds. The text index keeps serving and following its records, and
// the refused call registers nothing, the indexes listed before the conflict
// included.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericOverTextIsRefused(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	text := timestampIndex
	text.Numeric = false
	require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{text}))
	putTimestamp(t, a, "1", 9)
	putTimestamp(t, a, "2", 1000)

	added := kvstore.EntityIndex{FieldName: "Added", JSONFieldName: "timestamp", Numeric: true}
	err := a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{added, timestampIndex})
	var conflict *signalerrors.SignalError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, signalerrors.ErrAlreadyExists, conflict.Code)
	assert.Contains(t, conflict.Message, "messages.Timestamp")

	_, err = a.ScanIndex(ctx, "messages.Added", nil, nil)
	require.Error(t, err, "the refused call registered an index")

	putTimestamp(t, a, "3", 50)
	for id, value := range map[string]string{"1": "9", "2": "1000", "3": "50"} {
		keys, err := a.QueryIndex(ctx, "messages.Timestamp", []byte(value))
		require.NoError(t, err)
		assert.Equal(t, [][]byte{[]byte("messages/" + id)}, keys)
	}
}

// TestEmbeddedKVStore_TextIndexDefinitionDoesNotSurviveRestart holds the
// engine behaviour the refusal above rests on: a reopened engine has no
// definition of an entity index, so a numeric one meets no text index there.
func TestEmbeddedKVStore_TextIndexDefinitionDoesNotSurviveRestart(t *testing.T) {
	dir := t.TempDir()
	store := openEmbedded(t, dir)
	text := timestampIndex
	text.Numeric = false
	require.NoError(t, store.RegisterEntityIndexes("messages", []kvstore.EntityIndex{text}))
	putTimestamp(t, store, "1", 9)
	require.NoError(t, store.Close())
	store.stg = nil

	reopened := openEmbedded(t, dir)
	names, err := reopened.engine.Lookup(context.Background(), index.IndexListRequest{})
	require.NoError(t, err)
	assert.Empty(t, names)
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithDeletes
// registers text, compound and numeric indexes while records are deleted
// through another adapter over the engine. No index keeps an entry of a
// deleted record.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithDeletes(t *testing.T) {
	const records = 20
	ctx := context.Background()
	for range 20 {
		a := newTestAdapter(t)
		b := &engineKVStoreAdapter{stg: a.stg, engine: a.engine}
		for i := range records {
			putTimestamp(t, a, strconv.Itoa(i), int64(i))
		}

		var wg sync.WaitGroup
		var registered error
		wg.Go(func() { registered = a.RegisterEntityIndexes("messages", raceIndexes) })
		wg.Go(func() {
			for i := range records {
				assert.NoError(t, b.Delete(ctx, "messages/"+strconv.Itoa(i)))
			}
		})
		wg.Wait()

		require.NoError(t, registered)
		assert.Empty(t, scannedKeys(t, a, nil, nil))
		text, err := a.ScanIndex(ctx, "messages.Text", nil, nil)
		require.NoError(t, err)
		assert.Empty(t, text)
	}
}

// raceIndexes has one index of each form registration builds.
var raceIndexes = []kvstore.EntityIndex{
	timestampIndex,
	{FieldName: "Text", JSONFieldName: "timestamp"},
	{FieldNames: []string{"Timestamp", "Text"}, JSONFieldNames: []string{"timestamp", "timestamp"}},
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithQueries runs
// every index read while indexes are registered. A read before its index
// exists may fail; the race detector judges the rest.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithQueries(t *testing.T) {
	ctx := context.Background()
	for range 20 {
		a := newTestAdapter(t)
		for i := range 20 {
			putTimestamp(t, a, strconv.Itoa(i), int64(i))
		}

		var wg sync.WaitGroup
		var registered error
		wg.Go(func() { registered = a.RegisterEntityIndexes("messages", raceIndexes) })
		for _, read := range []func(){
			func() { _, _ = a.QueryIndex(ctx, "messages.Text", []byte("7")) },
			func() { _, _ = a.ScanIndex(ctx, "messages.Timestamp", nil, nil) },
			func() {
				_, _ = a.QueryCompoundIndex(ctx, "messages.Timestamp_Text", [][]byte{[]byte("7"), []byte("7")})
			},
			func() { _, _ = a.ScanCompoundIndex(ctx, "messages.Timestamp_Text", [][]byte{[]byte("7")}, nil, nil) },
		} {
			wg.Go(func() {
				for range 50 {
					read()
				}
			})
		}
		wg.Wait()

		require.NoError(t, registered)
		keys, err := a.QueryIndex(ctx, "messages.Text", []byte("7"))
		require.NoError(t, err)
		assert.Equal(t, [][]byte{[]byte("messages/7")}, keys)
	}
}

// TestEngineKVStoreAdapter_Put_UniqueLookupFailureRefusesTheWrite fails the
// uniqueness lookup with errors QueryIndex reports as an empty result.
func TestEngineKVStoreAdapter_Put_UniqueLookupFailureRefusesTheWrite(t *testing.T) {
	ctx := context.Background()
	assertUnchanged := func(t *testing.T, a *engineKVStoreAdapter) {
		t.Helper()
		stored, err := a.Get(ctx, "prekeys/1")
		require.NoError(t, err)
		assert.JSONEq(t, `{"key_id":9}`, string(stored))
		exists, err := a.Exists(ctx, "prekeys/2")
		require.NoError(t, err)
		assert.False(t, exists, "a refused write is not stored")
	}

	t.Run("missing index", func(t *testing.T) {
		a := newTestAdapter(t)
		require.NoError(t, a.RegisterEntityIndexes("prekeys", []kvstore.EntityIndex{keyIDIndex}))
		require.NoError(t, putKeyID(a, "1", "9"))
		require.NoError(t, a.dropIndex("prekeys.KeyID"))

		var missing *index.NotFoundError
		require.ErrorAs(t, putKeyID(a, "2", "9"), &missing)
		require.ErrorAs(t, putKeyID(a, "1", "10"), &missing)
		assertUnchanged(t, a)
	})

	t.Run("storage fault", func(t *testing.T) {
		fault := errors.New("io: block not found")
		stg := &countingStorage{MemoryStorage: memory.NewStorage(), n: math.MaxInt32, ferr: fault}
		t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
		a := &engineKVStoreAdapter{stg: stg, engine: engine.NewKVEngine(stg)}
		require.NoError(t, a.RegisterEntityIndexes("prekeys", []kvstore.EntityIndex{keyIDIndex}))
		require.NoError(t, putKeyID(a, "1", "9"))
		stg.n = stg.cnt.Load()

		require.ErrorContains(t, putKeyID(a, "2", "9"), fault.Error())
		require.ErrorContains(t, putKeyID(a, "1", "10"), fault.Error())
		assertUnchanged(t, a)
	})
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithOneFailing
// races a registration that fails, and drops the numeric index it built,
// against one of the same index through another adapter over the engine. The
// index outlives both.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ConcurrentWithOneFailing(t *testing.T) {
	unique := kvstore.EntityIndex{FieldName: "Unique", JSONFieldName: "dup", Unique: true, Numeric: true}
	for i := range 100 {
		a := newTestAdapter(t)
		require.NoError(t, a.Put(context.Background(), "messages/1", []byte(`{"timestamp":1,"dup":7}`)))
		require.NoError(t, a.Put(context.Background(), "messages/2", []byte(`{"timestamp":2,"dup":7}`)))
		b := &engineKVStoreAdapter{stg: a.stg, engine: a.engine}

		var wg sync.WaitGroup
		var failing, other error
		wg.Go(func() {
			failing = a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex, unique})
		})
		wg.Go(func() {
			other = b.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex})
		})
		wg.Wait()

		require.Error(t, failing)
		require.NoError(t, other)
		_, err := a.ScanIndex(context.Background(), "messages.Timestamp", nil, nil)
		require.NoError(t, err, "iteration %d: a registration reported success for an index it does not hold", i)
	}
}

// oneFaultStorage fails the one NewIterator call numbered fault, counting
// from the first call after arm, and no other.
type oneFaultStorage struct {
	*memory.MemoryStorage
	cnt, fault atomic.Int32
}

func (s *oneFaultStorage) arm(fault int32) {
	s.cnt.Store(0)
	s.fault.Store(fault)
}

func (s *oneFaultStorage) NewIterator(opts *storage.IteratorOptions) storage.Iterator {
	if n := s.cnt.Add(1); n == s.fault.Load() {
		return &failIter{err: errors.New("io: disk failure")}
	}
	return s.MemoryStorage.NewIterator(opts)
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericFaultAfterClear arms
// one storage fault at every iterator a numeric registration opens, from the
// index clear through the backfill to the check of the built index, until
// none is left to fail. Each failure leaves no index, and a retry builds it.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_NumericFaultAfterClear(t *testing.T) {
	failures := 0
	for fault := int32(1); ; fault++ {
		stg := &oneFaultStorage{MemoryStorage: memory.NewStorage()}
		t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
		a := &engineKVStoreAdapter{stg: stg, engine: engine.NewKVEngine(stg)}
		putTimestamp(t, a, "1", 9)
		putTimestamp(t, a, "2", 100)

		stg.arm(fault)
		err := a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex})
		stg.arm(0)
		if err == nil {
			// The fault fell past the last iterator registration reads, or
			// the registration read around it: the index is complete.
			assert.Equal(t, []string{"messages/1"}, scannedKeys(t, a, nil, []byte("100")))
			break
		}
		failures++
		_, scanErr := a.ScanIndex(context.Background(), "messages.Timestamp", nil, nil)
		require.Error(t, scanErr, "fault %d left the incomplete index registered", fault)

		require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex}), "retry after fault %d", fault)
		assert.Equal(t, []string{"messages/1"}, scannedKeys(t, a, nil, []byte("100")))
	}
	t.Logf("%d fault points refused the registration", failures)
	assert.GreaterOrEqual(t, failures, 2, "a fault after the index clear was never reached")
}

func requireAlreadyExists(t *testing.T, err error, name string) {
	t.Helper()
	var conflict *signalerrors.SignalError
	require.ErrorAs(t, err, &conflict)
	assert.Equal(t, signalerrors.ErrAlreadyExists, conflict.Code)
	assert.Contains(t, conflict.Message, name)
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ChangedDefinitionIsRefused
// registers a unique index again with one property changed. The original keeps
// answering and refusing duplicates, and an index listed before the changed
// one is not registered.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ChangedDefinitionIsRefused(t *testing.T) {
	ctx := context.Background()
	numeric := kvstore.EntityIndex{FieldName: "A", JSONFieldName: "a", Unique: true, Numeric: true}
	text := kvstore.EntityIndex{FieldName: "A", JSONFieldName: "a", Unique: true}
	compound := kvstore.EntityIndex{FieldNames: []string{"A", "B"}, JSONFieldNames: []string{"a", "b"}, Unique: true}

	for _, tc := range []struct {
		name     string
		original kvstore.EntityIndex
		change   func(*kvstore.EntityIndex)
	}{
		{"numeric JSON field", numeric, func(i *kvstore.EntityIndex) { i.JSONFieldName = "b" }},
		{"numeric unique", numeric, func(i *kvstore.EntityIndex) { i.Unique = false }},
		{"numeric sparse", numeric, func(i *kvstore.EntityIndex) { i.Sparse = true }},
		{"numeric case sensitivity", numeric, func(i *kvstore.EntityIndex) { i.CaseSensitive = true }},
		{"text over numeric", numeric, func(i *kvstore.EntityIndex) { i.Numeric = false }},
		{"numeric over text", text, func(i *kvstore.EntityIndex) { i.Numeric = true }},
		{"text JSON field", text, func(i *kvstore.EntityIndex) { i.JSONFieldName = "b" }},
		{"text unique", text, func(i *kvstore.EntityIndex) { i.Unique = false }},
		{"text sparse", text, func(i *kvstore.EntityIndex) { i.Sparse = true }},
		{"text case sensitivity", text, func(i *kvstore.EntityIndex) { i.CaseSensitive = true }},
		{"compound JSON fields", compound, func(i *kvstore.EntityIndex) { i.JSONFieldNames = []string{"b", "a"} }},
		{"compound unique", compound, func(i *kvstore.EntityIndex) { i.Unique = false }},
		{"compound sparse", compound, func(i *kvstore.EntityIndex) { i.Sparse = true }},
		{"single field over compound", compound, func(i *kvstore.EntityIndex) {
			*i = kvstore.EntityIndex{FieldName: "A_B", JSONFieldName: "a", Unique: true}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestAdapter(t)
			require.NoError(t, a.Put(ctx, "things/1", []byte(`{"a":9,"b":5}`)))
			require.NoError(t, a.RegisterEntityIndexes("things", []kvstore.EntityIndex{tc.original}))

			changed := tc.original
			tc.change(&changed)
			added := kvstore.EntityIndex{FieldName: "Added", JSONFieldName: "a", Numeric: true}
			name, _ := defineIndex("things", tc.original)
			requireAlreadyExists(t, a.RegisterEntityIndexes("things", []kvstore.EntityIndex{added, changed}), name)

			names, err := a.engine.Lookup(ctx, index.IndexListRequest{})
			require.NoError(t, err)
			assert.Equal(t, []string{name}, names)

			require.NoError(t, a.Put(ctx, "things/2", []byte(`{"a":10,"b":5}`)))
			require.Error(t, a.Put(ctx, "things/3", []byte(`{"a":9,"b":5}`)), "the index is no longer unique")
			var keys [][]byte
			if tc.original.IsCompound() {
				keys, err = a.QueryCompoundIndex(ctx, name, [][]byte{[]byte("9"), []byte("5")})
			} else {
				keys, err = a.QueryIndex(ctx, name, []byte("9"))
			}
			require.NoError(t, err)
			assert.Equal(t, [][]byte{[]byte("things/1")}, keys)
		})
	}
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ForeignScopeIsRefused
// registers indexes under a name or key prefix the engine cannot keep. Each is
// refused as unsupported and nothing is registered, the index listed before it
// included. The same index with the engine's own name and prefix spelled out
// is registered and answers under that name.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ForeignScopeIsRefused(t *testing.T) {
	ctx := context.Background()
	for kind, idx := range map[string]kvstore.EntityIndex{
		"numeric":  {FieldName: "A", JSONFieldName: "a", Unique: true, Numeric: true},
		"text":     {FieldName: "A", JSONFieldName: "a", Unique: true},
		"compound": {FieldNames: []string{"A", "B"}, JSONFieldNames: []string{"a", "b"}, Unique: true},
	} {
		for _, tc := range []struct {
			name       string
			entityType string
			change     func(*kvstore.EntityIndex, string)
		}{
			{"database-qualified name", "things", func(i *kvstore.EntityIndex, own string) { i.IndexName = "db." + own }},
			{"namespaced prefix", "things", func(i *kvstore.EntityIndex, _ string) { i.KeyPrefix = "tenant/things/" }},
			{"name and prefix", "things", func(i *kvstore.EntityIndex, own string) {
				i.IndexName, i.KeyPrefix = "tenant/db/"+own, "tenant/db/things/"
			}},
			{"namespaced entity type", "tenant/db/things", func(*kvstore.EntityIndex, string) {}},
		} {
			t.Run(kind+" "+tc.name, func(t *testing.T) {
				a := newTestAdapter(t)
				own, _ := defineIndex(tc.entityType, idx)
				foreign := idx
				tc.change(&foreign, own)
				added := kvstore.EntityIndex{FieldName: "Added", JSONFieldName: "a", Numeric: true}
				err := a.RegisterEntityIndexes(tc.entityType, []kvstore.EntityIndex{added, foreign})
				require.ErrorIs(t, err, kvstore.ErrIndexUnsupported)

				names, err := a.engine.Lookup(ctx, index.IndexListRequest{})
				require.NoError(t, err)
				assert.Empty(t, names)
			})
		}
		t.Run(kind+" own name and prefix", func(t *testing.T) {
			a := newTestAdapter(t)
			own, _ := defineIndex("things", idx)
			spelled := idx
			spelled.IndexName, spelled.KeyPrefix = own, "things/"
			require.NoError(t, a.RegisterEntityIndexes("things", []kvstore.EntityIndex{spelled}))
			require.NoError(t, a.RegisterEntityIndexes("things", []kvstore.EntityIndex{idx}), "the default spelling is the same index")

			require.NoError(t, a.Put(ctx, "things/1", []byte(`{"a":9,"b":5}`)))
			require.Error(t, a.Put(ctx, "things/2", []byte(`{"a":9,"b":5}`)), "the index is not unique")
			var keys [][]byte
			var err error
			if idx.IsCompound() {
				keys, err = a.QueryCompoundIndex(ctx, own, [][]byte{[]byte("9"), []byte("5")})
			} else {
				keys, err = a.QueryIndex(ctx, own, []byte("9"))
			}
			require.NoError(t, err)
			assert.Equal(t, [][]byte{[]byte("things/1")}, keys)
		})
	}
}

type scopedEntity struct {
	ID   uint64 `json:"id"`
	Name string `json:"name" index:"true"`
}

func (e *scopedEntity) EntityID() uint64      { return e.ID }
func (e *scopedEntity) SetEntityID(id uint64) { e.ID = id }

// TestEngineKVStoreAdapter_DatabaseDAOFindsItsRecords queries an indexed field
// through a DAO that qualifies its index names with a database. A planned query
// falls back to a full scan; a direct index query is refused, not left empty.
func TestEngineKVStoreAdapter_DatabaseDAOFindsItsRecords(t *testing.T) {
	ctx := context.Background()
	d, err := dao.New(newTestAdapter(t), "things", func() *scopedEntity { return &scopedEntity{} }, dao.WithDatabase("db"))
	require.NoError(t, err)
	require.NoError(t, d.Save(ctx, &scopedEntity{ID: 1, Name: "a"}))
	require.NoError(t, d.Save(ctx, &scopedEntity{ID: 2, Name: "b"}))

	_, err = d.QueryByIndex(ctx, "Name", "b")
	require.ErrorIs(t, err, kvstore.ErrIndexUnsupported)

	found, err := d.Find(ctx).Where("Name = ?", "b").Execute()
	require.NoError(t, err)
	require.Len(t, found, 1)
	assert.Equal(t, uint64(2), found[0].ID)
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_SameDefinitionIsANoOp
// repeats a registration while every storage read fails, so a repeat that
// touches an index fails.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_SameDefinitionIsANoOp(t *testing.T) {
	stg := &countingStorage{MemoryStorage: memory.NewStorage(), n: math.MaxInt32, ferr: errors.New("io: disk failure")}
	t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
	a := &engineKVStoreAdapter{stg: stg, engine: engine.NewKVEngine(stg)}
	unique := kvstore.EntityIndex{FieldName: "Unique", JSONFieldName: "timestamp", Unique: true, Numeric: true}
	indexes := append([]kvstore.EntityIndex{unique, unique}, raceIndexes...)
	putTimestamp(t, a, "1", 9)
	require.NoError(t, a.RegisterEntityIndexes("messages", indexes))

	stg.n = stg.cnt.Load()
	require.NoError(t, a.RegisterEntityIndexes("messages", indexes))
	for _, idx := range indexes {
		require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{idx}))
	}

	stg.n = math.MaxInt32
	assert.Equal(t, []string{"messages/1"}, scannedKeys(t, a, nil, nil))
	require.Error(t, a.Put(context.Background(), "messages/2", []byte(`{"timestamp":9}`)))
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_ConflictWithinOneCall lists
// one name as numeric and as text. Nothing is registered, so either
// definition can be registered afterwards.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_ConflictWithinOneCall(t *testing.T) {
	ctx := context.Background()
	text := timestampIndex
	text.Numeric = false
	for _, order := range [][]kvstore.EntityIndex{{timestampIndex, text}, {text, timestampIndex}} {
		for _, retry := range order {
			a := newTestAdapter(t)
			putTimestamp(t, a, "1", 9)
			putTimestamp(t, a, "2", 100)
			requireAlreadyExists(t, a.RegisterEntityIndexes("messages", order), "messages.Timestamp")
			names, err := a.engine.Lookup(ctx, index.IndexListRequest{})
			require.NoError(t, err)
			assert.Empty(t, names)

			require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{retry}))
			inOrder := "messages/2" // "100" < "50" < "9" as text
			if retry.Numeric {
				inOrder = "messages/1"
			}
			assert.Equal(t, []string{inOrder}, scannedKeys(t, a, nil, []byte("50")))
		}
	}
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_FailureRecordsNoDefinition
// follows a failed registration with one that defines the same names
// differently.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_FailureRecordsNoDefinition(t *testing.T) {
	a := newTestAdapter(t)
	putTimestamp(t, a, "1", 9)
	putTimestamp(t, a, "2", 9)
	text := kvstore.EntityIndex{FieldName: "Text", JSONFieldName: "timestamp", Unique: true}
	require.Error(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{timestampIndex, text}))

	asText := timestampIndex
	asText.Numeric = false
	text.Unique = false
	require.NoError(t, a.RegisterEntityIndexes("messages", []kvstore.EntityIndex{asText, text}))
	assert.ElementsMatch(t, []string{"messages/1", "messages/2"}, scannedKeys(t, a, nil, nil))
}

// TestEngineKVStoreAdapter_RegisterEntityIndexes_FailingIsInvisibleToReaders
// reads through a second adapter while a registration builds indexes and then
// fails on stored duplicates. No read is answered by an index it rolled back.
func TestEngineKVStoreAdapter_RegisterEntityIndexes_FailingIsInvisibleToReaders(t *testing.T) {
	ctx := context.Background()
	for _, duplicate := range []kvstore.EntityIndex{
		{FieldName: "Unique", JSONFieldName: "dup", Unique: true, Numeric: true},
		{FieldName: "Unique", JSONFieldName: "dup", Unique: true},
	} {
		for range 20 {
			a := newTestAdapter(t)
			b := &engineKVStoreAdapter{stg: a.stg, engine: a.engine}
			for i := range 50 {
				require.NoError(t, a.Put(ctx, "messages/"+strconv.Itoa(i), fmt.Appendf(nil, `{"timestamp":%d,"dup":7}`, i)))
			}

			var wg, reading sync.WaitGroup
			var done atomic.Bool
			for _, read := range []func() bool{
				func() bool {
					keys, err := b.QueryIndex(ctx, "messages.Timestamp", []byte("7"))
					return len(keys) > 0 || err != nil
				},
				func() bool { _, err := b.ScanIndex(ctx, "messages.Timestamp", nil, nil); return err == nil },
				func() bool {
					_, err := b.QueryCompoundIndex(ctx, "messages.Timestamp_Text", [][]byte{[]byte("7"), []byte("7")})
					return err == nil
				},
				func() bool {
					_, err := b.ScanCompoundIndex(ctx, "messages.Timestamp_Text", [][]byte{[]byte("7")}, nil, []byte("9"))
					return err == nil
				},
			} {
				reading.Add(1)
				wg.Go(func() {
					answered := read()
					reading.Done()
					for !done.Load() && !answered {
						answered = read()
					}
					assert.False(t, answered, "a read was answered by a rolled-back index")
				})
			}
			reading.Wait()
			err := a.RegisterEntityIndexes("messages", append(raceIndexes[:len(raceIndexes):len(raceIndexes)], duplicate))
			done.Store(true)
			wg.Wait()
			require.Error(t, err)
		}
	}
}

// -- engineKVStoreAdapter: QueryIndex --

// TestEngineKVStoreAdapter_UnregisteredIndexIsUnsupported queries an index that
// was never registered: each query must refuse it, not answer "no matches".
func TestEngineKVStoreAdapter_UnregisteredIndexIsUnsupported(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	for name, query := range map[string]func() error{
		"QueryIndex":         func() error { _, err := a.QueryIndex(ctx, "messages.None", []byte("v")); return err },
		"ScanIndex":          func() error { _, err := a.ScanIndex(ctx, "messages.None", nil, nil); return err },
		"QueryCompoundIndex": func() error { _, err := a.QueryCompoundIndex(ctx, "messages.None", nil); return err },
		"ScanCompoundIndex":  func() error { _, err := a.ScanCompoundIndex(ctx, "messages.None", nil, nil, nil); return err },
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, query(), kvstore.ErrIndexUnsupported)
		})
	}
}

func TestEngineKVStoreAdapter_QueryIndex_AfterRegister(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()

	require.NoError(t, a.RegisterEntityIndexes("contacts", []kvstore.EntityIndex{
		{FieldName: "UUID", JSONFieldName: "uuid", Unique: true},
	}))

	// With no data inserted the result is nil/empty, but must not error.
	keys, err := a.QueryIndex(ctx, "contacts.UUID", []byte("some-uuid"))
	require.NoError(t, err)
	// May be nil or empty slice; neither is an error.
	_ = keys
}

func TestEngineKVStoreAdapter_QueryIndex_NonNotFoundError(t *testing.T) {
	// countingStorage lets every iterator that registration opens (index
	// clear and backfill) succeed, then injects an I/O error on the next
	// iterator creation, inside StoragePebbleIndex.Get. QueryIndex returns it.
	stg := &countingStorage{
		MemoryStorage: memory.NewStorage(),
		n:             math.MaxInt32,
		ferr:          errors.New("io: disk failure"),
	}
	t.Cleanup(func() { _ = stg.MemoryStorage.Close() })
	eng := engine.NewKVEngine(stg)
	a := &engineKVStoreAdapter{stg: stg, engine: eng}

	ctx := context.Background()
	require.NoError(t, a.RegisterEntityIndexes("contacts", []kvstore.EntityIndex{
		{FieldName: "UUID", JSONFieldName: "uuid"},
	}))
	stg.n = stg.cnt.Load()

	_, err := a.QueryIndex(ctx, "contacts.UUID", []byte("some-uuid"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "disk failure")
}

// -- engineKVStoreAdapter: ScanIndex --

func TestEngineKVStoreAdapter_ScanIndex_NonExistentReturnsError(t *testing.T) {
	a := newTestAdapter(t)
	_, err := a.ScanIndex(context.Background(), "messages.NoSuchIndex", nil, nil)
	require.Error(t, err)
}

func TestEngineKVStoreAdapter_ScanIndex_RegisteredReturnsNilOrEmpty(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.RegisterEntityIndexes("contacts", []kvstore.EntityIndex{
		{FieldName: "UUID", JSONFieldName: "uuid", Unique: true},
	}))
	m, err := a.ScanIndex(ctx, "contacts.UUID", nil, nil)
	require.NoError(t, err)
	_ = m
}

// -- engineKVStoreAdapter: QueryCompoundIndex --

func TestEngineKVStoreAdapter_QueryCompoundIndex_NonExistentReturnsError(t *testing.T) {
	a := newTestAdapter(t)
	_, err := a.QueryCompoundIndex(context.Background(), "messages.NoSuchCompound", nil)
	require.Error(t, err)
}

func TestEngineKVStoreAdapter_QueryCompoundIndex_RegisteredReturnsNilOrEmpty(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.RegisterEntityIndexes("jobs", []kvstore.EntityIndex{
		{FieldNames: []string{"QueueType", "Status"}, JSONFieldNames: []string{"queueType", "status"}},
	}))
	keys, err := a.QueryCompoundIndex(ctx, "jobs.QueueType_Status", [][]byte{[]byte("send"), []byte("0")})
	require.NoError(t, err)
	_ = keys
}

// -- engineKVStoreAdapter: ScanCompoundIndex --

func TestEngineKVStoreAdapter_ScanCompoundIndex_NonExistentReturnsError(t *testing.T) {
	a := newTestAdapter(t)
	_, err := a.ScanCompoundIndex(context.Background(), "messages.NoSuchCompound", nil, nil, nil)
	require.Error(t, err)
}

func TestEngineKVStoreAdapter_ScanCompoundIndex_RegisteredReturnsResult(t *testing.T) {
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.RegisterEntityIndexes("jobs", []kvstore.EntityIndex{
		{FieldNames: []string{"QueueType", "Status"}, JSONFieldNames: []string{"queueType", "status"}},
	}))
	m, err := a.ScanCompoundIndex(ctx, "jobs.QueueType_Status", [][]byte{[]byte("send")}, nil, nil)
	require.NoError(t, err)
	_ = m
}

// -- engineKVStoreAdapter: Get error path --

func TestEngineKVStoreAdapter_Get_EmptyKeyReturnsNil(t *testing.T) {
	// An empty key causes the underlying storage to return ErrEmptyKey.
	// The adapter absorbs the error and returns nil, nil.
	a := newTestAdapter(t)
	val, err := a.Get(context.Background(), "")
	require.NoError(t, err)
	assert.Nil(t, val)
}

// -- engineKVStoreAdapter: ScanCompoundIndex success branch --

func TestEngineKVStoreAdapter_ScanCompoundIndex_WithNonNilRange(t *testing.T) {
	// With a non-nil rangeEnd the engine calls ScanCompound (not GetPrefix).
	// ScanCompound returns map[string][][]byte, so the type assertion succeeds
	// and the "return m, nil" branch (line 157) is covered.
	a := newTestAdapter(t)
	ctx := context.Background()
	require.NoError(t, a.RegisterEntityIndexes("jobs", []kvstore.EntityIndex{
		{FieldNames: []string{"QueueType", "Status"}, JSONFieldNames: []string{"queueType", "status"}},
	}))
	m, err := a.ScanCompoundIndex(ctx, "jobs.QueueType_Status", [][]byte{[]byte("send")}, nil, []byte("z"))
	require.NoError(t, err)
	_ = m
}

// -- NewEmbeddedKVStore --

func TestNewEmbeddedKVStore_Success(t *testing.T) {
	dir := t.TempDir()
	store, err := NewEmbeddedKVStore(dir)
	require.NoError(t, err)
	require.NotNil(t, store)
	t.Cleanup(func() { _ = store.(*engineKVStoreAdapter).Close() })
}

// TestEmbeddedKVStore_CloseReleasesTheDirectory checks the directory can be reopened after Close.
func TestEmbeddedKVStore_CloseReleasesTheDirectory(t *testing.T) {
	dir := t.TempDir()

	store, err := NewEmbeddedKVStore(dir)
	require.NoError(t, err)
	require.NoError(t, store.(*engineKVStoreAdapter).Close())

	reopened, err := NewEmbeddedKVStore(dir)
	require.NoError(t, err, "the directory lock was not released")
	require.NoError(t, reopened.(*engineKVStoreAdapter).Close())
}

// A zero adapter has nothing to close, and saying so is cheaper than making
// every caller check.
func TestEmbeddedKVStore_CloseIsSafeWithoutStorage(t *testing.T) {
	require.NoError(t, (&engineKVStoreAdapter{}).Close())
}

func TestNewEmbeddedKVStore_InvalidPath(t *testing.T) {
	// /dev/null is a character device; creating a PebbleDB subdirectory there fails.
	_, err := NewEmbeddedKVStore("/dev/null/invalid")
	require.Error(t, err)
}

// -- engineKVStoreAdapter: interface compliance --

func TestEngineKVStoreAdapter_ImplementsKVStore(t *testing.T) {
	var _ kvstore.KVStore = (*engineKVStoreAdapter)(nil)
}
