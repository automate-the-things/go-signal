package daostore

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	signalerrors "github.com/jeremyhahn/go-signal/pkg/errors"

	"github.com/jeremyhahn/go-qrdb/pkg/engine"
	"github.com/jeremyhahn/go-qrdb/pkg/index"
	"github.com/jeremyhahn/go-qrdb/pkg/kvstore"
	"github.com/jeremyhahn/go-qrdb/pkg/protocol"
	"github.com/jeremyhahn/go-qrdb/pkg/storage"
	pebble "github.com/jeremyhahn/go-qrdb/pkg/storage/pebble"
	"github.com/jeremyhahn/go-quicraft/pkg/sm"
)

// NewEmbeddedKVStore returns an in-process QRDB KVStore on PebbleDB.
func NewEmbeddedKVStore(dataDir string) (kvstore.KVStore, error) {
	pebbleCfg := pebble.DefaultConfig(filepath.Join(dataDir, "pebble"))
	stg, err := pebble.New(pebbleCfg)
	if err != nil {
		return nil, signalerrors.Wrap(signalerrors.ErrInternal, "create pebble storage", err)
	}

	eng := engine.NewKVEngine(stg)

	return &engineKVStoreAdapter{
		stg:    stg,
		engine: eng,
	}, nil
}

type engineKVStoreAdapter struct {
	stg    storage.Storage
	engine *engine.KVEngine
}

// engineState is shared by every adapter over one engine. A registration, its
// rollback included, and every Put and Delete hold mu for writing: the engine
// reads its index maps in PutWithIndexes and DeleteWithIndexes without a lock
// of its own. Every index query and scan holds mu for reading, because the
// engine shows an index as soon as it is built, before the registration that
// built it has succeeded. Code that runs with mu held uses lookupIndexKeys and
// scanIndexKeys, which take no lock.
type engineState struct {
	mu sync.RWMutex
	// indexes holds the definition of every registered index by engine name.
	// The engine skips a name it holds without comparing definitions.
	indexes map[string]indexDefinition
	// unique holds the unique numeric indexes, which the adapter enforces
	// because the engine does not.
	unique map[string]uniqueNumeric
}

// indexDefinition is everything a registration says about an index. An index
// over more than one field is compound.
type indexDefinition struct {
	fields        []string
	jsonFields    []string
	numeric       bool
	unique        bool
	sparse        bool
	caseSensitive bool
}

func (d indexDefinition) equal(o indexDefinition) bool {
	return slices.Equal(d.fields, o.fields) &&
		slices.Equal(d.jsonFields, o.jsonFields) &&
		d.numeric == o.numeric &&
		d.unique == o.unique &&
		d.sparse == o.sparse &&
		d.caseSensitive == o.caseSensitive
}

// defineIndex returns the name the engine gives idx, and its definition. The
// definition shares no memory with idx.
func defineIndex(entityType string, idx kvstore.EntityIndex) (string, indexDefinition) {
	def := indexDefinition{
		fields:        []string{idx.FieldName},
		jsonFields:    []string{idx.JSONFieldName},
		numeric:       idx.Numeric,
		unique:        idx.Unique,
		sparse:        idx.Sparse,
		caseSensitive: idx.CaseSensitive,
	}
	if idx.IsCompound() {
		def.fields = slices.Clone(idx.FieldNames)
		def.jsonFields = slices.Clone(idx.JSONFieldNames)
	}
	return entityType + "." + strings.Join(def.fields, "_"), def
}

// checkIndexScope refuses an index the engine cannot keep under the name and
// key prefix the caller resolved. The engine names every entity index
// "{entityType}.{FieldName}" and maintains it over "{entityType}/", so any
// other name or prefix would register an index that queries miss or that holds
// no records. The error wraps kvstore.ErrIndexUnsupported, on which a DAO
// plans full scans.
func checkIndexScope(entityType, name string, idx kvstore.EntityIndex) error {
	prefix := entityType + "/"
	if idx.IndexName != "" && idx.IndexName != name {
		return signalerrors.Wrap(signalerrors.ErrInvalidArgument,
			"index "+idx.IndexName+" can only be named "+name, kvstore.ErrIndexUnsupported)
	}
	if got := idx.ResolvedPrefix(entityType); got != prefix {
		return signalerrors.Wrap(signalerrors.ErrInvalidArgument,
			"index "+name+" can only cover "+prefix+", not "+got, kvstore.ErrIndexUnsupported)
	}
	// An entity type of three or more segments reads as a namespace, which the
	// engine puts in front of the prefix a second time.
	if scope := string(engine.ComposeIndexScope(name, prefix)); scope != prefix {
		return signalerrors.Wrap(signalerrors.ErrInvalidArgument,
			"index "+name+" would cover "+scope+", not "+prefix, kvstore.ErrIndexUnsupported)
	}
	return nil
}

// uniqueNumeric is the scope and field of a unique numeric index.
type uniqueNumeric struct {
	prefix string
	field  string
}

var (
	statesMu sync.Mutex
	states   = map[*engine.KVEngine]*engineState{}
)

func (a *engineKVStoreAdapter) state() *engineState {
	statesMu.Lock()
	defer statesMu.Unlock()
	st := states[a.engine]
	if st == nil {
		st = &engineState{
			indexes: map[string]indexDefinition{},
			unique:  map[string]uniqueNumeric{},
		}
		states[a.engine] = st
	}
	return st
}

func (a *engineKVStoreAdapter) Put(ctx context.Context, key string, value []byte) error {
	st := a.state()
	st.mu.Lock()
	defer st.mu.Unlock()
	for name, u := range st.unique {
		if err := a.checkUniqueWrite(ctx, name, u, key, value); err != nil {
			return err
		}
	}
	return a.engine.PutWithIndexes([]byte(key), value)
}

// checkUniqueWrite refuses a write whose value of a unique numeric index's
// field is the number another record holds. The index lookup compares
// canonical numbers, so 9, 9.0 and 9e0 are one value. A lookup that fails, on
// a missing index too, refuses the write. The caller holds the state lock.
func (a *engineKVStoreAdapter) checkUniqueWrite(ctx context.Context, name string, u uniqueNumeric, key string, value []byte) error {
	if !strings.HasPrefix(key, u.prefix) {
		return nil
	}
	v, ok := jsonFieldText(value, u.field)
	if !ok {
		return nil
	}
	keys, err := a.lookupIndexKeys(ctx, name, v)
	if err != nil {
		return err
	}
	for _, k := range keys {
		if string(k) != key {
			return &index.UniqueViolationError{IndexName: name, FieldValue: v, ExistingKey: k, NewKey: []byte(key)}
		}
	}
	return nil
}

// jsonFieldText returns the text of a top-level JSON number or string field,
// the form the index lookup parses.
func jsonFieldText(value []byte, field string) ([]byte, bool) {
	var doc map[string]json.RawMessage
	if json.Unmarshal(value, &doc) != nil {
		return nil, false
	}
	raw, ok := doc[field]
	if !ok {
		return nil, false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return []byte(s), true
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return []byte(n), true
	}
	return nil, false
}

func (a *engineKVStoreAdapter) Get(_ context.Context, key string) ([]byte, error) {
	val, err := a.stg.Get([]byte(key))
	if err != nil {
		return nil, nil
	}
	return val, nil
}

func (a *engineKVStoreAdapter) Delete(_ context.Context, key string) error {
	st := a.state()
	st.mu.Lock()
	defer st.mu.Unlock()
	return a.engine.DeleteWithIndexes([]byte(key))
}

func (a *engineKVStoreAdapter) Scan(_ context.Context, prefix string, fn func(key string, value []byte) error) error {
	prefixBytes := []byte(prefix)
	opts := &storage.IteratorOptions{}
	if len(prefixBytes) > 0 {
		opts.LowerBound = prefixBytes
		opts.UpperBound = incrementPrefixBytes(prefixBytes)
	}
	iter := a.stg.NewIterator(opts)
	defer func() { _ = iter.Close() }()

	for iter.SeekToFirst(); iter.Valid(); iter.Next() {
		key := iter.Key()
		if !hasBytePrefix(key, prefixBytes) {
			break
		}
		keyCopy := make([]byte, len(key))
		copy(keyCopy, key)
		valCopy := make([]byte, len(iter.Value()))
		copy(valCopy, iter.Value())
		if err := fn(string(keyCopy), valCopy); err != nil {
			return err
		}
	}
	return iter.Error()
}

func (a *engineKVStoreAdapter) List(ctx context.Context, prefix string) ([]string, error) {
	var keys []string
	err := a.Scan(ctx, prefix, func(key string, _ []byte) error {
		keys = append(keys, key)
		return nil
	})
	return keys, err
}

func (a *engineKVStoreAdapter) Exists(_ context.Context, key string) (bool, error) {
	return a.stg.Exists([]byte(key))
}

// RegisterEntityIndexes registers the entity type's indexes, all or none.
// Repeating a definition changes nothing. A definition that differs from the
// registered one of the same name, or from another in the same call, is
// refused before any change, as is one whose resolved name or key prefix is not
// the entity type's own (checkIndexScope). Definitions live in memory only, so a
// data directory whose text index becomes numeric is no conflict: after a reopen
// no index of the name is registered, and the create rebuilds the entries.
func (a *engineKVStoreAdapter) RegisterEntityIndexes(entityType string, indexes []kvstore.EntityIndex) (err error) {
	st := a.state()
	st.mu.Lock()
	defer st.mu.Unlock()

	defs := map[string]indexDefinition{}
	var pending []kvstore.EntityIndex
	for _, idx := range indexes {
		name, def := defineIndex(entityType, idx)
		if err := checkIndexScope(entityType, name, idx); err != nil {
			return err
		}
		known, ok := st.indexes[name]
		if !ok {
			known, ok = defs[name]
		}
		if !ok {
			defs[name] = def
			pending = append(pending, idx)
			continue
		}
		if !known.equal(def) {
			return signalerrors.New(signalerrors.ErrAlreadyExists,
				"index "+name+" is already registered with a different definition")
		}
	}
	if len(pending) == 0 {
		return nil
	}

	// The numeric indexes this call built are dropped when it fails, so
	// registration is all-or-nothing, as RegisterEntityType is.
	var added []string
	defer func() {
		if err == nil {
			return
		}
		for _, name := range added {
			err = errors.Join(err, a.dropIndex(name))
		}
	}()

	unique := map[string]uniqueNumeric{}
	engineIndexes := make([]engine.EntityIndex, 0, len(pending))
	for _, idx := range pending {
		if idx.Numeric && !idx.IsCompound() {
			name := entityType + "." + idx.FieldName
			added = append(added, name)
			if err := a.createNumericIndex(name, entityType, idx); err != nil {
				return err
			}
			if idx.Unique {
				if err := a.checkStoredUnique(name); err != nil {
					return err
				}
				unique[name] = uniqueNumeric{prefix: entityType + "/", field: idx.JSONFieldName}
			}
			continue
		}
		engineIndexes = append(engineIndexes, engine.EntityIndex{
			FieldName:      idx.FieldName,
			JSONFieldName:  idx.JSONFieldName,
			FieldNames:     idx.FieldNames,
			JSONFieldNames: idx.JSONFieldNames,
			Unique:         idx.Unique,
			Sparse:         idx.Sparse,
			CaseSensitive:  idx.CaseSensitive,
		})
	}
	if err := a.engine.RegisterEntityType(entityType, engineIndexes); err != nil {
		return err
	}
	maps.Copy(st.indexes, defs)
	maps.Copy(st.unique, unique)
	return nil
}

// createNumericIndex builds a numerically ordered index from the stored
// records. engine.EntityIndex has no numeric form, so the index is created by
// the engine's index command, whose indexes every Put and Delete maintain.
func (a *engineKVStoreAdapter) createNumericIndex(name, entityType string, idx kvstore.EntityIndex) error {
	cmd, err := protocol.EncodeIndexCreateOpts(name, idx.JSONFieldName, protocol.IndexCreateOptions{
		Sparse:    idx.Sparse,
		Numeric:   true,
		KeyPrefix: entityType + "/",
	})
	if err != nil {
		return err
	}
	if err := a.apply(cmd); err != nil {
		return err
	}
	// The command skips a record it fails to index and reports that only by
	// refusing pages of the index.
	_, err = a.engine.Lookup(context.Background(), index.IndexPageRequest{IndexName: name, Limit: 1})
	return err
}

func (a *engineKVStoreAdapter) dropIndex(name string) error {
	cmd, err := protocol.EncodeIndexDrop(name)
	if err != nil {
		return err
	}
	return a.apply(cmd)
}

// checkStoredUnique refuses a unique numeric index whose stored records hold
// one number twice. The index groups its entries by canonical number. The
// caller holds the state lock.
func (a *engineKVStoreAdapter) checkStoredUnique(name string) error {
	groups, err := a.scanIndexKeys(context.Background(), name, nil, nil)
	if err != nil {
		return err
	}
	for value, keys := range groups {
		if len(keys) > 1 {
			return &index.UniqueViolationError{IndexName: name, FieldValue: []byte(value), ExistingKey: keys[0], NewKey: keys[1]}
		}
	}
	return nil
}

// apply runs one engine command and returns its failure, whether the engine
// reports it as an error or in the result.
func (a *engineKVStoreAdapter) apply(cmd []byte) error {
	results := make([]sm.Result, 1)
	if err := a.engine.Update(context.Background(), []sm.Entry{{Cmd: cmd}}, results); err != nil {
		return err
	}
	if msg, failed := protocol.DecodeAppError(results[0].Data); failed {
		return signalerrors.New(signalerrors.ErrInternal, msg)
	}
	return nil
}

// requireIndex refuses a query of an index that was never registered, which an
// empty answer would pass off as an index with no matches. The caller holds
// the state lock.
func (st *engineState) requireIndex(name string) error {
	if _, ok := st.indexes[name]; !ok {
		return signalerrors.Wrap(signalerrors.ErrNotFound, "index "+name+" is not registered", kvstore.ErrIndexUnsupported)
	}
	return nil
}

func (a *engineKVStoreAdapter) QueryIndex(ctx context.Context, indexName string, value []byte) ([][]byte, error) {
	st := a.state()
	st.mu.RLock()
	defer st.mu.RUnlock()
	if err := st.requireIndex(indexName); err != nil {
		return nil, err
	}
	return a.lookupIndexKeys(ctx, indexName, value)
}

// lookupIndexKeys returns the keys an index holds for value, and every error
// of the lookup. The caller holds the state lock.
func (a *engineKVStoreAdapter) lookupIndexKeys(ctx context.Context, indexName string, value []byte) ([][]byte, error) {
	result, err := a.engine.Lookup(ctx, index.IndexQueryRequest{IndexName: indexName, Value: value})
	if err != nil {
		return nil, err
	}
	keys, ok := result.([][]byte)
	if !ok {
		return nil, signalerrors.New(signalerrors.ErrInternal, "unexpected result of a lookup in index "+indexName)
	}
	return keys, nil
}

func (a *engineKVStoreAdapter) ScanIndex(ctx context.Context, indexName string, start, end []byte) (map[string][][]byte, error) {
	st := a.state()
	st.mu.RLock()
	defer st.mu.RUnlock()
	if err := st.requireIndex(indexName); err != nil {
		return nil, err
	}
	return a.scanIndexKeys(ctx, indexName, start, end)
}

// scanIndexKeys returns an index's keys by value. The caller holds the state
// lock.
func (a *engineKVStoreAdapter) scanIndexKeys(ctx context.Context, indexName string, start, end []byte) (map[string][][]byte, error) {
	result, err := a.engine.Lookup(ctx, index.IndexScanRequest{IndexName: indexName, Start: start, End: end})
	if err != nil {
		return nil, err
	}
	m, ok := result.(map[string][][]byte)
	if !ok {
		return nil, signalerrors.New(signalerrors.ErrInternal, "unexpected result of a scan of index "+indexName)
	}
	return m, nil
}

func (a *engineKVStoreAdapter) QueryCompoundIndex(ctx context.Context, indexName string, values [][]byte) ([][]byte, error) {
	st := a.state()
	st.mu.RLock()
	defer st.mu.RUnlock()
	if err := st.requireIndex(indexName); err != nil {
		return nil, err
	}
	result, err := a.engine.Lookup(ctx, index.CompoundIndexQueryRequest{IndexName: indexName, Values: values})
	if err != nil {
		return nil, err
	}
	keys, ok := result.([][]byte)
	if !ok {
		return nil, nil
	}
	return keys, nil
}

func (a *engineKVStoreAdapter) ScanCompoundIndex(ctx context.Context, indexName string, prefixValues [][]byte, rangeStart, rangeEnd []byte) (map[string][][]byte, error) {
	st := a.state()
	st.mu.RLock()
	defer st.mu.RUnlock()
	if err := st.requireIndex(indexName); err != nil {
		return nil, err
	}
	result, err := a.engine.Lookup(ctx, index.CompoundIndexScanRequest{IndexName: indexName, PrefixValues: prefixValues, RangeStart: rangeStart, RangeEnd: rangeEnd})
	if err != nil {
		return nil, err
	}
	m, ok := result.(map[string][][]byte)
	if !ok {
		return nil, nil
	}
	return m, nil
}

func hasBytePrefix(b, prefix []byte) bool {
	if len(b) < len(prefix) {
		return false
	}
	for i := range prefix {
		if b[i] != prefix[i] {
			return false
		}
	}
	return true
}

func incrementPrefixBytes(b []byte) []byte {
	result := make([]byte, len(b))
	copy(result, b)
	for i := len(result) - 1; i >= 0; i-- {
		if result[i] < 0xff {
			result[i]++
			return result
		}
		result[i] = 0
	}
	return append(result, 0)
}

// Close releases PebbleDB and its directory lock; NewDefaultDAOStore reaches it through io.Closer.
func (a *engineKVStoreAdapter) Close() error {
	if a.stg == nil {
		return nil
	}
	statesMu.Lock()
	delete(states, a.engine)
	statesMu.Unlock()
	return a.stg.Close()
}

var (
	_ kvstore.KVStore = (*engineKVStoreAdapter)(nil)
	_ io.Closer       = (*engineKVStoreAdapter)(nil)
)
