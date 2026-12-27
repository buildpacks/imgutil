package testhelpers_test

import (
	"errors"
	"testing"

	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	h "github.com/buildpacks/imgutil/testhelpers"
)

func TestHelpers(t *testing.T) {
	spec.Run(t, "TestHelpers", testHelpers, spec.Parallel(), spec.Report(report.Terminal{}))
}

func testHelpers(t *testing.T, when spec.G, it spec.S) {
	when("#AssertNilE", func() {
		it("does not fail when actual is nil", func() {
			fakeT := &testing.T{}
			done := make(chan bool, 1)

			go func() {
				completed := false
				defer func() { done <- completed }()
				h.AssertNilE(fakeT, nil)
				completed = true
			}()

			h.AssertEq(t, <-done, true)
			h.AssertEq(t, fakeT.Failed(), false)
		})

		it("marks the test as failed without stopping execution when actual is non-nil", func() {
			fakeT := &testing.T{}
			done := make(chan int, 1)

			go func() {
				stepsRun := 0
				defer func() { done <- stepsRun }()
				h.AssertNilE(fakeT, errors.New("first cleanup failure"))
				stepsRun++
				h.AssertNilE(fakeT, errors.New("second cleanup failure"))
				stepsRun++
			}()

			h.AssertEq(t, <-done, 2)
			h.AssertEq(t, fakeT.Failed(), true)
		})
	})
}
