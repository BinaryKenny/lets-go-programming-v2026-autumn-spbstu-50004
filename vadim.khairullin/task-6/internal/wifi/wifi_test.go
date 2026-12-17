package wifi

import (
	"errors"
	"net"
	"testing"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/require"
)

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

func TestGetNames(t *testing.T) {

	for _, test := range NameCases() {
		mockInterfaces := mockIfaces(nil, test.interfaces)
		mockHandle := NewMockWiFiHandle(t)
		mockHandle.EXPECT().Interfaces().Return(mockInterfaces, test.errExpected)

		service := New(mockHandle)
		names, err := service.GetNames()

		if test.wantError {
			require.ErrorContains(t, err, test.errExpected.Error())
			require.Nil(t, names)
		} else {
			require.NoError(t, err)

			expected := test.interfaces
			if expected == nil {
				expected = []string{}
			}

			require.Equal(t, names, expected)
		}
	}
}

func TestGetAddresses(t *testing.T) {

	for _, test := range AddressCases() {
		mockInterfaces := mockIfaces(test.interfaces, nil)
		mockHandle := NewMockWiFiHandle(t)
		mockHandle.EXPECT().Interfaces().Return(mockInterfaces, test.errExpected)

		service := New(mockHandle)
		addrs, err := service.GetAddresses()

		if test.wantError {
			require.ErrorContains(t, err, test.errExpected.Error())
			require.Nil(t, addrs)
		} else {
			require.NoError(t, err)

			result := []net.HardwareAddr{}
			for _, addr := range addrs {
				result = append(result, addr)
			}

			require.Equal(t, result, addrs)
		}
	}
}

func mockIfaces(addrs []string, names []string) []*wifi.Interface {
	var interfaces []*wifi.Interface

	if (names == nil) || (len(names) == 0) {
		for i, addrStr := range addrs {
			hwAddr, err := net.ParseMAC(addrStr)
			if err != nil {
				continue
			}

			iface := &wifi.Interface{
				Index:        i + 1,
				Name:         "eth0",
				HardwareAddr: hwAddr,
				PHY:          1,
				Device:       1,
				Type:         wifi.InterfaceTypeAPVLAN,
				Frequency:    0,
			}
			interfaces = append(interfaces, iface)
		}
	} else if (addrs == nil) || (len(addrs) == len(names)) {

		for i, name := range names {

			iface := &wifi.Interface{
				Index:        i + 1,
				Name:         name,
				HardwareAddr: nil,
				PHY:          1,
				Device:       1,
				Type:         wifi.InterfaceTypeAPVLAN,
				Frequency:    0,
			}
			interfaces = append(interfaces, iface)
		}
	} else {

		return nil
	}

	return interfaces
}
