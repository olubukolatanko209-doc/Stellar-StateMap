package exporter

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCodeEntrySet_Add(t *testing.T) {
	s := NewCodeEntrySet()
	s.Add("hash-1", "key-1")
	s.Add("hash-2", "key-2")

	assert.Equal(t, 2, s.Count())
	assert.True(t, s.Has("hash-1"))
	assert.False(t, s.Has("hash-3"))
}

func TestCodeEntrySet_Dedup(t *testing.T) {
	s := NewCodeEntrySet()
	s.Add("hash-1", "key-1")
	s.Add("hash-1", "key-1b") // same hash, updated key

	assert.Equal(t, 1, s.Count())
	assert.Equal(t, "key-1b", s.ByHash["hash-1"])
}

func TestCodeEntrySet_EmptyHashIgnored(t *testing.T) {
	s := NewCodeEntrySet()
	s.Add("", "key-1")
	assert.Equal(t, 0, s.Count())
}

func TestCodeEntrySet_FormatAsXDRList(t *testing.T) {
	s := NewCodeEntrySet()
	s.Add("h1", "KEY1")
	s.Add("h2", "KEY2")

	out := s.FormatAsXDRList()
	assert.Equal(t, "KEY1\nKEY2\n", out)
}
