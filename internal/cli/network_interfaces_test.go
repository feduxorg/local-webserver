package cli

import "testing"

func TestInvalidNetworkInterfaceErrorShowsNumberAsDigits(t *testing.T) {
	err := InvalidNetworkInterfaceError{InterfaceNumber: 42}

	got := err.Error()
	want := "Unknown interface number: 42"

	if got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestGetRefusesNumberOutsideOfList(t *testing.T) {
	list := InterfaceList{Interfaces: []NetworkInterface{{Name: "lo", Network: "127.0.0.1/8"}}}

	for _, number := range []int{-1, 1, 2} {
		if _, err := list.Get(number); err == nil {
			t.Errorf("Get(%d) returned no error", number)
		}
	}
}
