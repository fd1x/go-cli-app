package buildinfo

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSummary_Unstamped(t *testing.T) {
	assert.Equal(t, "dev", Summary())
}

func TestSummary_Stamped(t *testing.T) {
	origVersion, origCommit, origDate := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = origVersion, origCommit, origDate })

	Version, Commit, Date = "v1.2.3", "abc1234", "2026-08-15T12:00:00Z"
	assert.Equal(t, "v1.2.3 (abc1234, 2026-08-15T12:00:00Z)", Summary())
}

func TestSummary_PartialStamp(t *testing.T) {
	origVersion, origCommit, origDate := Version, Commit, Date
	t.Cleanup(func() { Version, Commit, Date = origVersion, origCommit, origDate })

	Version, Commit, Date = "v1.2.3", "abc1234", "unknown"
	assert.Equal(t, "v1.2.3 (abc1234)", Summary())
}

func TestCacheToken_DevIsNonEmpty(t *testing.T) {
	require.NotEmpty(t, CacheToken)
	// A dev build must not reuse the literal placeholder as the token.
	assert.NotEqual(t, "dev", CacheToken)
}
