package db

import (
	"errors"
	"testing"
)

type RowTestDb struct {
	names       []string
	errExpected error
}

var testTable = []RowTestDb{
	{names: []string{"Ivan", "Sanya"}},
	{names: nil, errExpected: errors.New("Special Error")},
	{names: nil, errExpected: nil},
}

func TestGetName(t *testing.T) {

}
