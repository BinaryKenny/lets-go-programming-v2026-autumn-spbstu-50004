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
