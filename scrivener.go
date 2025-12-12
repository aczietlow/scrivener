package main

import (
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

type OpticalDrive struct {
	Name      string
	DevPath   string
	SysfsPath string
}

const root = "/sys/block/"

const srRoot = "/sys/devices/pci0000:00/0000:00:11.4/ata1/host0/target0:0:0/0:0:0:0/block/"

type blockSysFS struct {
	Name           string
	AbsPath        string
	AttributePaths []string
}

func main() {
	fileSystem := os.DirFS(root)
	// blocks := blocksysfs{
	// 	name:  "sr0",
	// 	paths: []string{},
	// }

	blocks := []blockSysFS{}

	// blocks := blocksysfs{
	// 	name:  "sr0",
	// 	paths: []string{},
	// }
	// Get all loaded block devices.
	err := fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		blocks

		return nil
	})

	if err != nil {
		log.Fatal(err)
	}

	err = fs.WalkDir(fileSystem, "sr0", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		info, err := d.Info()
		sub := filepath.Join(srRoot, path)

		parentDir, _ := filepath.Split(path)

		// temp fix to skip bdi for now
		if info.Mode().Type() == fs.ModeSymlink {
			destination, err := os.Readlink(sub)
			if err != nil {
				return err
			}

			var destinationAbs string
			if filepath.IsAbs(destination) {
				destinationAbs = destination
			} else {
				// resolve relative symlinks.
				// fmt.Printf("path: %v\n", path)
				// fmt.Printf("parentDir: %v\n", parentDir)
				// fmt.Printf("sub path: %v\n", sub)
				// fmt.Printf("destination: %v\n", destination)
				destinationAbs = filepath.Join(srRoot, parentDir, destination)
			}

			subTree := os.DirFS(destinationAbs)

			err = fs.WalkDir(subTree, ".", func(subPath string, subD fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				blocks.paths = append(blocks.paths, subPath)
				return nil
			})

			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		log.Fatal(err)
	}
	for _, path := range blocks.paths {
		fmt.Printf("path %v\n", path)
	}

}

func symLinkWalk() []string {
	return []string{}
}
