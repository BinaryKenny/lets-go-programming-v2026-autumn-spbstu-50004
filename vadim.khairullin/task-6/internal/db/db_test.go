package db

import (
	"errors"

	"github.com/DATA-DOG/go-sqlmock"
)

var errTest = errors.New("test error")

type testCase struct {
	name        string
	rows        *sqlmock.Rows
	queryErr    error
	want        []string
	wantErr     error
	wantErrText string
}

func newCases() []testCase {
	return []testCase{
		{
			name: "success",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Sanya"),
			want: []string{"Ivan", "Sanya"},
		},
		{
			name: "empty result",
			rows: sqlmock.NewRows([]string{"name"}),
			want: nil,
		},
		{
			name:        "query error",
			queryErr:    errTest,
			wantErr:     errTest,
			wantErrText: "db query",
		},
		{
			name:        "scan error on NULL",
			rows:        sqlmock.NewRows([]string{"name"}).AddRow(nil),
			wantErrText: "rows scanning",
		},
		{
			name: "rows error on second row",
			rows: sqlmock.NewRows([]string{"name"}).AddRow("Ivan").AddRow("Sanya").
				RowError(1, errTest),
			wantErr:     errTest,
			wantErrText: "rows error",
		},
	}
}
