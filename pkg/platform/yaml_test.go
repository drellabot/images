package platform_test

import (
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/stretchr/testify/assert"

	"github.com/osbuild/images/internal/common"
	"github.com/osbuild/images/pkg/arch"
	"github.com/osbuild/images/pkg/platform"
)

func TestPlatformYamlSmoke(t *testing.T) {
	inputYAML := []byte(`
        arch: "x86_64"
        bios_platform: i386-pc
        uefi_vendor: "fedora"
        image_format: "qcow2"
        qcow2_compat: "1.1"
        packages:
          bios:
            - grub2-pc
        build_packages:
          bios:
            - grub2-pc-as-bp
        boot_files:
          - src: "/usr/share/uboot/rpi_arm64/u-boot.bin"
            dst: "/boot/efi/rpi-u-boot.bin"
        extra_uefi_architectures:
          - "ia32"
`)
	var pc platform.Data
	err := yaml.Unmarshal(inputYAML, &pc)
	assert.NoError(t, err)
	expected := platform.Data{
		Arch:         common.Must(arch.FromString("x86_64")),
		BIOSPlatform: "i386-pc",
		UEFIVendor:   "fedora",
		ImageFormat:  platform.FORMAT_QCOW2,
		QCOW2Compat:  "1.1",
		Packages: map[string][]string{
			"bios": []string{"grub2-pc"},
		},
		BuildPackages: map[string][]string{
			"bios": []string{"grub2-pc-as-bp"},
		},
		BootFiles: []platform.BootFile{
			{Src: "/usr/share/uboot/rpi_arm64/u-boot.bin", Dst: "/boot/efi/rpi-u-boot.bin"},
		},
		FIPSMenu:               false,
		ExtraUEFIArchitectures: []string{"ia32"},
	}
	assert.Equal(t, expected, pc)
}

func TestPlatformYamlBootFilesFromBuild(t *testing.T) {
	inputYAML := []byte(`
        arch: "aarch64"
        image_format: "raw"
        boot_files:
          - src: "/usr/lib/ostree-boot/efi/config.txt"
            dst: "/boot/efi/config.txt"
          - src: "/usr/share/uboot/rpi_arm64/u-boot.bin"
            dst: "/boot/efi/rpi-u-boot.bin"
            from_build: true
`)
	var pd platform.Data
	err := yaml.Unmarshal(inputYAML, &pd)
	assert.NoError(t, err)
	expected := platform.Data{
		Arch:        common.Must(arch.FromString("aarch64")),
		ImageFormat: platform.FORMAT_RAW,
		BootFiles: []platform.BootFile{
			{Src: "/usr/lib/ostree-boot/efi/config.txt", Dst: "/boot/efi/config.txt"},
			{Src: "/usr/share/uboot/rpi_arm64/u-boot.bin", Dst: "/boot/efi/rpi-u-boot.bin", FromBuild: true},
		},
	}
	assert.Equal(t, expected, pd)
}

func TestPlatformYamlFIPSMenu(t *testing.T) {
	inputYAML := []byte(`
        arch: "x86_64"
        bios_platform: i386-pc
        uefi_vendor: "fedora"
        fips_menu: true
`)
	var pd platform.Data
	err := yaml.Unmarshal(inputYAML, &pd)
	assert.NoError(t, err)
	expected := platform.Data{
		Arch:         common.Must(arch.FromString("x86_64")),
		BIOSPlatform: "i386-pc",
		UEFIVendor:   "fedora",
		FIPSMenu:     true,
	}
	assert.Equal(t, expected, pd)
}
