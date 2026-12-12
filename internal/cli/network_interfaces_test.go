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
