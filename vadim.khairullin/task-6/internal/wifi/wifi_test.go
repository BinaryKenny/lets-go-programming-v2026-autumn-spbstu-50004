package wifi

import (
	"errors"
	"testing"
)

var errTest = errors.New("getting interfaces")

type testCase struct {
	interfaces  []string
	errExpected error
}

func AddressCases() []testCase {
	return []testCase{
		{
			interfaces:  []string{"00:11:22:33:44:55"},
			errExpected: nil,
		},
		{
			interfaces: nil,
			errExpected: errTest,
		},
	}
}

func TestGetAddresses(t *testing.T) {


	for _, case := range AddressCases() {

	}
}

func GetWifiHandle() WiFiHandle {

}
