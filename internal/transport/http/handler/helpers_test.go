package handler

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/volchkovski/empl-dept-api/internal/repository"
)

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		raw   string
		want  uint
		valid bool
	}{
		{raw: "1", want: 1, valid: true},
		{raw: "0", valid: false},
		{raw: "abc", valid: false},
		{raw: "-1", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			t.Parallel()
			got, err := parseID(tt.raw)
			if !tt.valid {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseParentUpdate(t *testing.T) {
	t.Parallel()

	t.Run("not set", func(t *testing.T) {
		t.Parallel()
		got, err := parseParentUpdate(nil)
		require.NoError(t, err)
		assert.False(t, got.Set)
	})

	t.Run("null", func(t *testing.T) {
		t.Parallel()
		raw := json.RawMessage("null")
		got, err := parseParentUpdate(&raw)
		require.NoError(t, err)
		assert.True(t, got.Set)
		assert.Nil(t, got.Value)
	})

	t.Run("id", func(t *testing.T) {
		t.Parallel()
		raw := json.RawMessage("5")
		got, err := parseParentUpdate(&raw)
		require.NoError(t, err)
		require.True(t, got.Set)
		require.NotNil(t, got.Value)
		assert.Equal(t, uint(5), *got.Value)
	})

	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		raw := json.RawMessage(`"x"`)
		_, err := parseParentUpdate(&raw)
		require.Error(t, err)
	})

	t.Run("zero", func(t *testing.T) {
		t.Parallel()
		raw := json.RawMessage("0")
		_, err := parseParentUpdate(&raw)
		require.Error(t, err)
	})
}

func TestParseParentUpdate_IntegrationWithRepoType(t *testing.T) {
	t.Parallel()

	raw := json.RawMessage("2")
	got, err := parseParentUpdate(&raw)
	require.NoError(t, err)

	var _ repository.ParentUpdate = got
}
