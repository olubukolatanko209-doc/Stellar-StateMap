package main

import (
	"context"
	"testing"

	"github.com/statemap/statemap/internal/store"
	"github.com/stretchr/testify/assert"
)

func TestCursorManager_Resume(t *testing.T) {
	s := store.NewMockStore()
	_ = s.SetCursor(context.Background(), "testnet", 1_234_500)

	cm := NewCursorManager("testnet")
	start, resumed := cm.StartLedger(context.Background(), s, 1_234_600)
	assert.True(t, resumed)
	assert.Equal(t, int64(1_234_501), start)
}

func TestCursorManager_FreshStart(t *testing.T) {
	s := store.NewMockStore() // no cursor set

	cm := NewCursorManager("testnet")
	start, resumed := cm.StartLedger(context.Background(), s, 1_000_000)
	assert.False(t, resumed)
	assert.Equal(t, int64(1_000_000-120_960), start)
}

func TestCursorManager_FreshStartClamped(t *testing.T) {
	s := store.NewMockStore()

	cm := NewCursorManager("testnet")
	start, resumed := cm.StartLedger(context.Background(), s, 50_000)
	assert.False(t, resumed)
	assert.Equal(t, int64(1), start)
}

func TestCursorManager_WithLookback(t *testing.T) {
	s := store.NewMockStore()

	cm := NewCursorManager("testnet").WithLookback(1000)
	start, _ := cm.StartLedger(context.Background(), s, 10_000)
	assert.Equal(t, int64(9_000), start)
}
