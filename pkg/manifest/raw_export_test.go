package manifest

import (
	"github.com/osbuild/images/pkg/platform"
)

var SplitBootFiles = splitBootFiles
var BootFilesCopyStage = bootFilesCopyStage
var AddBootFilesCopyStage = addBootFilesCopyStage
var AddBuildBootFilesCopyStage = addBuildBootFilesCopyStage

// Ensure the type alias is available for external tests
type TestBootFile = platform.BootFile
