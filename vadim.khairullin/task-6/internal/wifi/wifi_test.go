package wifi

import (
	"errors"
	"fmt"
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
	}
}

func TestGetAddresses(t *testing.T) {

	for _, test := range AddressCases() {
		mockInterfaces := mockIfaces(test.interfaces)
		mockHandle := NewMockWiFiHandle(t)
		mockHandle.EXPECT().Interfaces().Return(mockInterfaces, test.errExpected)

		service := New(mockHandle)
		addrs, err := service.GetAddresses()

		if test.wantError {
			require.ErrorContains(t, err, test.errExpected.Error())
			require.Nil(t, addrs)
		} else {
			require.NoError(t, err)
			require.NotNil(t, addrs)
		}
	}
}

func mockIfaces(addrs []string) []*wifi.Interface {
	var interfaces []*wifi.Interface

	for i, addrStr := range addrs {
		hwAddr, err := net.ParseMAC(addrStr)
		if err == nil {
			continue
		}

		iface := &wifi.Interface{
			Index:        i + 1,
			Name:         fmt.Sprintf("eth%d", i+1),
			HardwareAddr: hwAddr,
			PHY:          1,
			Device:       1,
			Type:         wifi.InterfaceTypeAPVLAN,
			Frequency:    0,
		}
		interfaces = append(interfaces, iface)
	}

	return interfaces
}
