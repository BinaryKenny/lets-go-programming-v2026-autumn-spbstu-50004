package db

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

var errForTests = errors.New("test error")

type RowTestDb struct {
	names       []string
	errExpected error
}

var testTable = []RowTestDb{
	{names: []string{"Ivan", "Sanya"}},
	{names: nil, errExpected: errForTests},
	{names: nil, errExpected: nil},
}

func TestGetName(t *testing.T) {
	mockDb, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}

	dbService := New(mockDb)
	defer mockDb.Close()

	for i, row := range testTable {
		mock.ExpectQuery("SELECT name FROM users").
			WillReturnRows(mockDbRows(row.names)).
			WillReturnError(row.errExpected)

		names, err := dbService.GetNames()

		if row.errExpected != nil {
			require.ErrorIs(t, err, row.errExpected, "row: %d, expected error: %w,"+
				" actual error: %w", i, row.errExpected, err)
			require.Nil(t, names, "row: %d, names must be nil", i)
			continue
		}

		require.Nil(t, err, "row: %d, errors must be nil", i)
		require.Equal(t, row.names, names, "row: %d, expected names:"+
			" %s, actual names: %s", i, row.names, names)
	}

	err = mock.ExpectationsWereMet()
	if err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}

func mockDbRows(names []string) *sqlmock.Rows {
	rows := sqlmock.NewRows([]string{"name"})
	for _, name := range names {
		rows.AddRow(name)
	}

	return rows
}
