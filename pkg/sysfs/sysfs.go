package sysfs

import (
	"io/fs"
	"os"
	"path/filepath"
)

type OpticalDrive struct {
	Name      string
	DevPath   string
	SysfsPath string
}

const blockRoot = "/sys/block/"

const sysRoot = "/sys/"

const srRoot = "/sys/devices/pci0000:00/0000:00:11.4/ata1/host0/target0:0:0/0:0:0:0/block/"

type blockSysFS struct {
	Name           string
	AbsPath        string
	AttributePaths []string
}

// Gets all block devices loaded by Kernel by parsing Sysfs
func GetBlockDevicesFromSysFs() ([]blockSysFS, error) {
	fileSystem := os.DirFS(blockRoot)
	blocks := []blockSysFS{}

	err := fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if path == "." || path == ".." {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return err
		}

		var destinationAbs string
		if info.Mode().Type() == fs.ModeSymlink {
			destinationAbs, err = GetLinkAbsolutePath(blockRoot, path)
		}

		blocks = append(blocks, blockSysFS{
			Name:    path,
			AbsPath: destinationAbs,
		})

		return nil
	})

	if err != nil {
		return []blockSysFS{}, err
	}

	return blocks, nil
}

func GetLinkAbsolutePath(workingDir, linkPath string) (string, error) {
	destination, err := os.Readlink(filepath.Join(workingDir, linkPath))
	if err != nil {
		return "", err
	}

	var destinationAbs string
	if filepath.IsAbs(destination) {
		destinationAbs = destination
	} else {
		destinationAbs = filepath.Join(workingDir, destination)
	}

	return destinationAbs, nil
}
