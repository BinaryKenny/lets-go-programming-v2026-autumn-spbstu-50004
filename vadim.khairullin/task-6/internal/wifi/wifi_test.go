package wifi

import "errors"

var errTest = errors.New("getting interfaces")

type testCase struct {
	interfaces  []string
	errExpected error
	wantError   bool
}
