package main

import (
	"github.com/aczietlow/scrivener/pkg/sysfs"
)

const blockRoot = "/sys/block/"

const sysRoot = "/sys/"

const srRoot = "/sys/devices/pci0000:00/0000:00:11.4/ata1/host0/target0:0:0/0:0:0:0/block/"

func main() {
	sysfs.WalkDir2(blockRoot, sysfs.ParseDir)
	// fileSystem := os.DirFS("/")
	//
	// err := sysfs.WalkDir(fileSystem, "sys/block", func(path string, d fs.DirEntry, err error) error {
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	fmt.Println(path)
	//
	// 	return nil
	// })
	// if err != nil {
	// 	fmt.Println(err)
	// }

	// blocks, err := sysfs.GetBlockDevicesFromSysFs()
	// if err != nil {
	// 	log.Fatal(err)
	// }
	//
	// for _, block := range blocks {
	// 	fileSystem := os.DirFS(block.AbsPath)
	// 	err = fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
	// 		if err != nil {
	// 			return err
	// 		}
	// 		if path == "." || path == ".." {
	// 			return nil
	// 		}
	//
	// 		info, err := d.Info()
	// 		if err != nil {
	// 			return err
	// 		}
	//
	// 		var destinationAbs string
	// 		if info.Mode().Type() == fs.ModeSymlink {
	// 			destinationAbs, err = sysfs.GetLinkAbsolutePath(block.AbsPath, path)
	// 			if err != nil {
	// 				return err
	// 			}
	//
	// 			// link, _ := os.Readlink(path)
	// 			link, _ := os.Readlink(filepath.Join(block.AbsPath, path))
	//
	// 			fmt.Printf("root: %s\npath: %s\ndestination Link: %s\ndestAbs: %s\n", block.AbsPath, path, link, destinationAbs)
	// 			subTree := os.DirFS(destinationAbs)
	//
	// 			err = fs.WalkDir(subTree, ".", func(subPath string, subD fs.DirEntry, err error) error {
	// 				if err != nil {
	// 					return err
	// 				}
	// 				block.AttributePaths = append(block.AttributePaths, subPath)
	// 				return nil
	// 			})
	//
	// 			if err != nil {
	// 				return err
	// 			}
	// 		}
	//
	// 		return nil
	// 	})
	// 	if err != nil {
	// 		log.Fatal(err)
	// 	}
	// }
	//
	// for _, b := range blocks {
	// 	if b.Name == "sr0" {
	// 		for _, p := range b.AttributePaths {
	// 			fmt.Printf("p - %s\n", p)
	// 		}
	// 	}
	// }

}
