package imgutil

import (
	"testing"

	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/sclevine/spec"
	"github.com/sclevine/spec/report"

	h "github.com/buildpacks/imgutil/testhelpers"
)

func TestCNBImage(t *testing.T) {
	spec.Run(t, "CNBImage", testCNBImage, spec.Parallel(), spec.Report(report.Terminal{}))
}

// configOnlyImage is as much of a v1.Image as the config file helpers need: they
// never look at the layers, so a previous image can be modelled by its config alone.
type configOnlyImage struct {
	v1.Image
	configFile *v1.ConfigFile
}

func (i configOnlyImage) ConfigFile() (*v1.ConfigFile, error) {
	return i.configFile, nil
}

func testCNBImage(t *testing.T, when spec.G, it spec.S) {
	when("#getHistory", func() {
		it("skips the history entries that belong to empty layers", func() {
			image := configOnlyImage{configFile: &v1.ConfigFile{
				RootFS: v1.RootFS{DiffIDs: make([]v1.Hash, 1)},
				History: []v1.History{
					{CreatedBy: "ENV FOO=bar", EmptyLayer: true},
					{CreatedBy: "layer-one"},
				},
			}}

			history, err := getHistory(0, image)
			h.AssertNil(t, err)
			h.AssertEq(t, history.CreatedBy, "layer-one")
			h.AssertEq(t, history.EmptyLayer, false)
		})

		it("returns an empty entry when the image has no history", func() {
			image := configOnlyImage{configFile: &v1.ConfigFile{
				RootFS: v1.RootFS{DiffIDs: make([]v1.Hash, 2)},
			}}

			history, err := getHistory(1, image)
			h.AssertNil(t, err)
			h.AssertEq(t, history, v1.History{})
		})

		it("reports the normalized length when the index is out of bounds", func() {
			image := configOnlyImage{configFile: &v1.ConfigFile{
				RootFS: v1.RootFS{DiffIDs: make([]v1.Hash, 2)},
			}}

			_, err := getHistory(5, image)
			h.AssertError(t, err, "wanted history at index 5; history has length 2")
		})
	})
}
