package translatable

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/databasetest"
	"github.com/nicolasbonnici/gorest/database/postgres"
	"github.com/nicolasbonnici/gorest/database/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// eagerDB answers every query with rows (or queryErr), letting the eager-load
// grouping logic be exercised without a real driver.
func eagerDB(dialect database.Dialect, rows []Translatable, queryErr error) *databasetest.Fake {
	return &databasetest.Fake{
		DialectValue: dialect,
		QueryFunc: func(context.Context, string, []any) (database.Rows, error) {
			if queryErr != nil {
				return nil, queryErr
			}
			data := make([][]any, len(rows))
			for i, r := range rows {
				data[i] = []any{r.ID, r.UserID, r.TranslatableID, r.Translatable, r.Locale, r.Content, r.UpdatedAt, r.CreatedAt}
			}
			return databasetest.NewRows(data...), nil
		},
	}
}

func lastCall(t *testing.T, db *databasetest.Fake) databasetest.Call {
	t.Helper()
	calls := db.Calls()
	require.NotEmpty(t, calls)
	return calls[len(calls)-1]
}

func newTranslation(resType string, resID uuid.UUID, locale string) Translatable {
	return Translatable{
		ID:             uuid.New(),
		TranslatableID: resID,
		Translatable:   resType,
		Locale:         locale,
		Content:        locale + "-content",
		CreatedAt:      time.Now(),
	}
}

func TestGetTranslationsForResources_GroupsInSingleQuery(t *testing.T) {
	postID1 := uuid.New()
	postID2 := uuid.New()

	rows := []Translatable{
		newTranslation("post", postID1, "en"),
		newTranslation("post", postID1, "fr"),
		newTranslation("post", postID1, "es"),
		newTranslation("post", postID1, "de"),
		newTranslation("post", postID2, "en"),
	}

	db := eagerDB(&sqlite.SQLiteDialect{}, rows, nil)
	svc := NewTranslatableService(db, &Config{SupportedLocales: []string{"en", "fr", "es", "de"}, DefaultLocale: "en"})

	grouped, err := svc.GetTranslationsForResources(context.Background(), "post", []uuid.UUID{postID1, postID2})
	require.NoError(t, err)

	assert.Equal(t, 1, len(db.Calls()), "eager-load must issue exactly one query")
	assert.Len(t, grouped[postID1], 4)
	assert.Len(t, grouped[postID2], 1)

	locales := make([]string, 0, 4)
	for _, tr := range grouped[postID1] {
		locales = append(locales, tr.Locale)
	}
	assert.Equal(t, []string{"en", "fr", "es", "de"}, locales, "per-resource locales preserved in row order")

	assert.Contains(t, lastCall(t, db).Query, "IN", "resource ids filtered with a single IN clause")
	assert.Equal(t, []any{"post", postID1, postID2}, lastCall(t, db).Args)
}

func TestGetTranslationsForResources_DeduplicatesIDs(t *testing.T) {
	postID := uuid.New()
	db := eagerDB(&postgres.PostgresDialect{}, nil, nil)
	svc := NewTranslatableService(db, &Config{SupportedLocales: []string{"en"}, DefaultLocale: "en"})

	_, err := svc.GetTranslationsForResources(context.Background(), "post", []uuid.UUID{postID, postID, postID})
	require.NoError(t, err)

	assert.Equal(t, []any{"post", postID}, lastCall(t, db).Args, "duplicate ids collapse to a single placeholder")
	assert.True(t, strings.Contains(lastCall(t, db).Query, "$1"), "postgres dialect uses numbered placeholders")
}

func TestGetTranslationsForResources_EmptyIDsSkipsQuery(t *testing.T) {
	db := eagerDB(&sqlite.SQLiteDialect{}, nil, nil)
	svc := NewTranslatableService(db, &Config{SupportedLocales: []string{"en"}, DefaultLocale: "en"})

	grouped, err := svc.GetTranslationsForResources(context.Background(), "post", nil)
	require.NoError(t, err)
	assert.Empty(t, grouped)
	assert.Equal(t, 0, len(db.Calls()), "no ids means no round-trip")
}

func TestGetTranslations_SingleResource(t *testing.T) {
	postID := uuid.New()
	rows := []Translatable{
		newTranslation("post", postID, "en"),
		newTranslation("post", postID, "fr"),
	}
	db := eagerDB(&sqlite.SQLiteDialect{}, rows, nil)
	svc := NewTranslatableService(db, &Config{SupportedLocales: []string{"en", "fr"}, DefaultLocale: "en"})

	got, err := svc.GetTranslations(context.Background(), "post", postID)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assert.Equal(t, 1, len(db.Calls()))
}

func TestGetTranslationsForResources_PropagatesQueryError(t *testing.T) {
	postID := uuid.New()
	db := eagerDB(&sqlite.SQLiteDialect{}, nil, errors.New("boom"))
	svc := NewTranslatableService(db, &Config{SupportedLocales: []string{"en"}, DefaultLocale: "en"})

	_, err := svc.GetTranslationsForResources(context.Background(), "post", []uuid.UUID{postID})
	require.Error(t, err)
}
