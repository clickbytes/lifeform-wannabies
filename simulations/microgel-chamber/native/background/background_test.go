package background

import "testing"

// TestLowerAgreesWithSupported checks the two halves of the package cannot
// disagree: where Lower does nothing it must not report a failure, and where it
// does something it must succeed for the process that is running the test.
//
// It does not check the priority afterwards. Reading it back would test the
// operating system, and the reason this package is kept small is that its effect
// is on scheduling only: the ensemble's own tables are the evidence that no
// result moves, and they are byte-identical at every priority and worker count.
func TestLowerAgreesWithSupported(t *testing.T) {
	err := Lower()
	if err != nil {
		t.Fatalf("Lower: %v (supported = %v)", err, Supported())
	}
	if !Supported() {
		// Calling it twice must still be harmless on a platform that ignores it.
		if err := Lower(); err != nil {
			t.Fatalf("second Lower on an unsupported platform: %v", err)
		}
	}
}

// TestLowerIsRepeatable makes sure a second call is not an error, since a caller
// may lower the priority of a process that is already lowered.
func TestLowerIsRepeatable(t *testing.T) {
	for i := 0; i < 3; i++ {
		if err := Lower(); err != nil {
			t.Fatalf("call %d: %v", i+1, err)
		}
	}
}
