package tests

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skudra-go/ant/internal/testdb"
)

// Truncate empties a table on every dialect, using DELETE FROM on SQLite
// because SQLite has no TRUNCATE TABLE statement (#378).
func TestTruncateEmptiesTheTable(t *testing.T) {
	testdb.ForEach(t, func(t *testing.T, target testdb.Target) {
		app := openApp(t, target)
		ann := seedUsers(t, app, "ann", 30)[0]
		ctx := t.Context()

		require.NoError(t, app.Posts.Insert(ctx, &Post{UserID: ann.ID, Title: "Hello"}))
		require.NoError(t, app.Posts.Truncate(ctx))

		n, err := app.Posts.Count(ctx)
		require.NoError(t, err)
		require.Zero(t, n)

		// Inserting after Truncate still succeeds cleanly.
		require.NoError(t, app.Posts.Insert(ctx, &Post{UserID: ann.ID, Title: "Again"}))

		n, err = app.Posts.Count(ctx)
		require.NoError(t, err)
		require.Equal(t, int64(1), n)
	})
}
