package wifi

import "errors"

var errTest = errors.New("getting interfaces")

type testCase struct {
	interfaces  []string
	errExpected error
	wantError   bool
}

func AddressCases() []testCase {
	return []testCase{
		{
			interfaces:  []string{"00:11:22:33:44:55", "aa:bb:cc:dd:ee:ff"},
			errExpected: nil,
			wantError:   false,
		},
		{
			interfaces:  nil,
			errExpected: errTest,
			wantError:   true,
		},
		{
			interfaces:  nil,
			errExpected: nil,
			wantError:   false,
		},
	}
}

func NameCases() []testCase {
	return []testCase{
		{
			interfaces:  nil,
			errExpected: errTest,
			wantError:   true,
		},
		{
			interfaces:  []string{"eth0", "en0"},
			errExpected: nil,
			wantError:   false,
		},
		{
			interfaces:  nil,
			errExpected: nil,
			wantError:   false,
		},
	}
}
