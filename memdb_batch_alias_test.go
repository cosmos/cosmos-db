package db

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemDBBatchCopiesKeyAndValueSlices(t *testing.T) {
	db := NewMemDB()
	defer db.Close()

	batch := db.NewBatch()
	defer batch.Close()

	key := []byte("k1")
	val := []byte("v1")
	require.NoError(t, batch.Set(key, val))

	// Mutate caller buffers before Write()
	key[1] = '2'
	val[1] = '2'

	require.NoError(t, batch.Write())

	got, err := db.Get([]byte("k1"))
	require.NoError(t, err)
	require.Equal(t, []byte("v1"), got)

	gotMutated, err := db.Get([]byte("k2"))
	require.NoError(t, err)
	require.Nil(t, gotMutated)
}
