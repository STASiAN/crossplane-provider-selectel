package config

import "github.com/crossplane/upjet/v2/pkg/config"

const (
	computeImage = "selectel_compute_image_v2"
	// attrLocalFilePath is the path of a file the Terraform provider uploads
	// as the data of an image.
	attrLocalFilePath = "local_file_path"
)

// NoLocalFiles removes the arguments that make the Terraform provider read a
// file of its own filesystem.
//
// In Terraform such a path points to a file of the user who runs it. Here it
// would point into the provider's pod: anyone allowed to create a
// ComputeImage could upload, and thereby read, any file the provider can
// read, e.g. the token of its service account. The data of an image is given
// through imageSourceUrl instead.
func NoLocalFiles() config.ResourceOption {
	return func(r *config.Resource) {
		if r.Name == computeImage {
			delete(r.TerraformResource.Schema, attrLocalFilePath)
		}
	}
}
