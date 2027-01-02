package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLogBufferRedactsSecretsAndFilters(t *testing.T) {
	b := newLogBuffer([]string{"my-token-123"})
	_, err := b.Write([]byte("connect with token=my-token-123 and password=Guest123\n"))
	require.NoError(t, err)
	_, err = b.Write([]byte("normal line\n"))
	require.NoError(t, err)

	lines := b.Snapshot(0, "")
	require.Len(t, lines, 2)
	require.NotContains(t, lines[0], "my-token-123")
	require.NotContains(t, lines[0], "Guest123")
	require.Contains(t, lines[0], "token=***")
	require.Contains(t, lines[0], "password=***")

	filtered := b.Snapshot(0, "NORMAL")
	require.Equal(t, []string{"normal line"}, filtered)
	require.Equal(t, []string{"normal line"}, b.Snapshot(1, "normal"))
	require.Empty(t, b.Snapshot(0, "not-exists"))
}

func TestLogBufferCapsLines(t *testing.T) {
	b := newLogBuffer(nil)
	for i := 0; i < maxUILogLines+20; i++ {
		_, err := b.Write([]byte(fmt.Sprintf("line-%d\n", i)))
		require.NoError(t, err)
	}
	lines := b.Snapshot(0, "")
	require.Len(t, lines, maxUILogLines)
	require.Equal(t, "line-20", lines[0])
	require.Equal(t, fmt.Sprintf("line-%d", maxUILogLines+19), lines[len(lines)-1])
}

func TestLogBufferStripsANSIAndHandlesPartialLines(t *testing.T) {
	b := newLogBuffer(nil)
	_, err := b.Write([]byte("\x1b[1;34mhello\x1b[0m"))
	require.NoError(t, err)
	require.Empty(t, b.Snapshot(0, ""))
	_, err = b.Write([]byte(" world\n"))
	require.NoError(t, err)
	lines := b.Snapshot(0, "")
	require.Len(t, lines, 1)
	require.True(t, strings.HasPrefix(lines[0], "hello world"))
}
