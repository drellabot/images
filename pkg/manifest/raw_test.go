package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/osbuild/images/internal/testdisk"
	"github.com/osbuild/images/pkg/manifest"
	"github.com/osbuild/images/pkg/osbuild"
	"github.com/osbuild/images/pkg/platform"
)

func TestSplitBootFilesEmpty(t *testing.T) {
	tree, build := manifest.SplitBootFiles(nil)
	assert.Nil(t, tree)
	assert.Nil(t, build)
}

func TestSplitBootFilesAllTree(t *testing.T) {
	input := []platform.BootFile{
		{Src: "/a", Dst: "/b"},
		{Src: "/c", Dst: "/d"},
	}
	tree, build := manifest.SplitBootFiles(input)
	assert.Equal(t, input, tree)
	assert.Nil(t, build)
}

func TestSplitBootFilesAllBuild(t *testing.T) {
	input := []platform.BootFile{
		{Src: "/a", Dst: "/b", FromBuild: true},
		{Src: "/c", Dst: "/d", FromBuild: true},
	}
	tree, build := manifest.SplitBootFiles(input)
	assert.Nil(t, tree)
	assert.Equal(t, input, build)
}

func TestSplitBootFilesMixed(t *testing.T) {
	input := []platform.BootFile{
		{Src: "/tree1", Dst: "/dst1"},
		{Src: "/build1", Dst: "/dst2", FromBuild: true},
		{Src: "/tree2", Dst: "/dst3"},
	}
	tree, build := manifest.SplitBootFiles(input)
	assert.Equal(t, []platform.BootFile{
		{Src: "/tree1", Dst: "/dst1"},
		{Src: "/tree2", Dst: "/dst3"},
	}, tree)
	assert.Equal(t, []platform.BootFile{
		{Src: "/build1", Dst: "/dst2", FromBuild: true},
	}, build)
}

func TestBootFilesCopyStage(t *testing.T) {
	bootFiles := []platform.BootFile{
		{Src: "/usr/share/uboot/u-boot.bin", Dst: "/boot/efi/rpi-u-boot.bin"},
		{Src: "/usr/lib/ostree-boot/efi/config.txt", Dst: "/boot/efi/config.txt"},
	}
	pt := testdisk.MakeFakePartitionTable("/", "/boot", "/boot/efi")
	inputs := osbuild.NewPipelineTreeInputs("root-tree", "os")

	stage, err := manifest.BootFilesCopyStage(bootFiles, inputs, "root-tree", "disk.img", pt)
	require.NoError(t, err)
	require.NotNil(t, stage)
}

func TestBootFilesCopyStageMultipleFiles(t *testing.T) {
	bootFiles := []platform.BootFile{
		{Src: "/usr/share/uboot/u-boot.bin", Dst: "/boot/efi/rpi-u-boot.bin"},
		{Src: "/usr/lib/ostree-boot/efi/start.elf", Dst: "/boot/efi/"},
		{Src: "/usr/lib/ostree-boot/efi/fixup.dat", Dst: "/boot/efi/"},
	}
	pt := testdisk.MakeFakePartitionTable("/", "/boot/efi")
	inputs := osbuild.NewPipelineTreeInputs("build-tree", "build")

	stage, err := manifest.BootFilesCopyStage(bootFiles, inputs, "build-tree", "disk.img", pt)
	require.NoError(t, err)
	require.NotNil(t, stage)
}
