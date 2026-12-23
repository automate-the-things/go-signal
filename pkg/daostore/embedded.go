package daostore

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"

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

func (a *engineKVStoreAdapter) Put(_ context.Context, key string, value []byte) error {
	return a.engine.PutWithIndexes([]byte(key), value)
}

func (a *engineKVStoreAdapter) Get(_ context.Context, key string) ([]byte, error) {
	val, err := a.stg.Get([]byte(key))
	if err != nil {
		return nil, nil
	}
	return val, nil
}

func (a *engineKVStoreAdapter) Delete(_ context.Context, key string) error {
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

func (a *engineKVStoreAdapter) RegisterEntityIndexes(entityType string, indexes []kvstore.EntityIndex) (err error) {
	// The numeric indexes this call added are dropped when it fails, so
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

	engineIndexes := make([]engine.EntityIndex, 0, len(indexes))
	for _, idx := range indexes {
		if idx.Numeric && !idx.IsCompound() {
			if idx.Unique {
				// The engine does not enforce uniqueness on a numeric index,
				// so a text index on the same field does.
				engineIndexes = append(engineIndexes, engine.EntityIndex{
					FieldName:     idx.FieldName + "#unique",
					JSONFieldName: idx.JSONFieldName,
					Unique:        true,
					Sparse:        idx.Sparse,
					CaseSensitive: true,
				})
			}
			name := entityType + "." + idx.FieldName
			registered, err := a.hasIndex(name)
			if err != nil {
				return err
			}
			if registered {
				continue
			}
			added = append(added, name)
			if err := a.createNumericIndex(name, entityType, idx); err != nil {
				return err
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
	return a.engine.RegisterEntityType(entityType, engineIndexes)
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

func (a *engineKVStoreAdapter) hasIndex(name string) (bool, error) {
	result, err := a.engine.Lookup(context.Background(), index.IndexListRequest{})
	if err != nil {
		return false, err
	}
	names, _ := result.([]string)
	return slices.Contains(names, name), nil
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

func (a *engineKVStoreAdapter) QueryIndex(ctx context.Context, indexName string, value []byte) ([][]byte, error) {
	result, err := a.engine.Lookup(ctx, index.IndexQueryRequest{IndexName: indexName, Value: value})
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return nil, nil
		}
		return nil, err
	}
	keys, ok := result.([][]byte)
	if !ok {
		return nil, nil
	}
	return keys, nil
}

func (a *engineKVStoreAdapter) ScanIndex(ctx context.Context, indexName string, start, end []byte) (map[string][][]byte, error) {
	result, err := a.engine.Lookup(ctx, index.IndexScanRequest{IndexName: indexName, Start: start, End: end})
	if err != nil {
		return nil, err
	}
	m, ok := result.(map[string][][]byte)
	if !ok {
		return nil, nil
	}
	return m, nil
}

func (a *engineKVStoreAdapter) QueryCompoundIndex(ctx context.Context, indexName string, values [][]byte) ([][]byte, error) {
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
	return a.stg.Close()
}

var (
	_ kvstore.KVStore = (*engineKVStoreAdapter)(nil)
	_ io.Closer       = (*engineKVStoreAdapter)(nil)
)
