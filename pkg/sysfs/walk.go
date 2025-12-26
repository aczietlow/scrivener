package sysfs

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

func walkDir(fsys fs.FS, name string, d fs.DirEntry, walkDirFn fs.WalkDirFunc) error {
	if err := walkDirFn(name, d, nil); err != nil || !d.IsDir() {
		if err == fs.SkipDir && d.IsDir() {
			// Successfully skipped directory.
			err = nil
		}
		return err
	}

	dirs, err := fs.ReadDir(fsys, name)
	if err != nil {
		// Second call, to report ReadDir error.
		err = walkDirFn(name, d, err)
		if err != nil {
			if err == fs.SkipDir && d.IsDir() {
				err = nil
			}
			return err
		}
	}

	for _, d1 := range dirs {
		if d1.Type() == fs.ModeSymlink {
			// fmt.Printf("d: %s\n", (path.Join("/", name, d1.Name())))
			link, err := os.Readlink(path.Join("/", name, d1.Name()))
			if err != nil {
				return err
			}
			var destinationAbs string
			if filepath.IsAbs(link) {
				destinationAbs = link
			} else {
				destinationAbs = path.Join(name, link)
			}
			fmt.Println(destinationAbs)
			// TODO: override d1 with dirEntry using destinationAbs
			dirs2, err := os.ReadDir(destinationAbs)
			if err != nil {
				return err
			}
			if len(dirs2) == 1 {
				fmt.Println(dirs2)
				d1 = dirs2[0]
			}
		}

		name1 := path.Join(name, d1.Name())
		if err := walkDir(fsys, name1, d1, walkDirFn); err != nil {
			if err == fs.SkipDir {
				break
			}
			return err
		}
	}
	return nil
}

func WalkDir(fsys fs.FS, root string, fn fs.WalkDirFunc) error {
	info, err := fs.Stat(fsys, root)
	if err != nil {
		err = fn(root, nil, err)
	} else {
		err = walkDir(fsys, root, fs.FileInfoToDirEntry(info), fn)
	}
	if err == fs.SkipDir || err == fs.SkipAll {
		return nil
	}
	return err
}

type FileNode struct {
	Name     string
	Filetype string
	IsDir    bool
	Children []*FileNode
	SymLinks []*FileNode
}

// err = fs.WalkDir(fileSystem, ".", func(path string, d fs.DirEntry, err error) error {
func ParseDir(path string, d fs.DirEntry, err error) error {
	if err != nil {
		return err
	}

	fmt.Printf("path:%s\n", path)
	return nil
}

func IsDir(root string, d fs.DirEntry) bool {
	info, err := d.Info()
	if err != nil {
		fmt.Printf("failed to stat info on directory: %s\n", d.Name())
		return false
	}
	var destinationAbs string
	if info.Mode().Type() == fs.ModeSymlink {

		destinationAbs, err = GetLinkAbsolutePath(root, d.Name())
		if err != nil {
			fmt.Printf("err getting link of path %s\n", filepath.Join(root, d.Name()))
			return false
		}
		fmt.Printf("Abs destination: %s\n", destinationAbs)
	}
	if !d.Type().IsDir() {
		return false
	}
	return true
}

func walkDir2(name string, d fs.DirEntry, walkDirFn fs.WalkDirFunc, depth int) error {
	// TODO: remove recursion limiter
	depth++
	if depth > 2 {
		fmt.Printf("depth of %d reached\n", depth)
		return nil
	}

	fmt.Printf("depth %d - attempting to parse %s\n", depth, name)

	// TODO: fix this to resolve the issue with links not actually being dirs
	// if err := walkDirFn(path, d, nil); err != nil || !d.IsDir() {
	if err := walkDirFn(name, d, nil); err != nil || !IsDir(name, d) {
		if err == fs.SkipDir && d.IsDir() {
			// Successfully skipped directory.
			err = nil
		}
		return err
	}

	dirs, err := os.ReadDir(name)
	if err != nil {
		// Second call, to report ReadDir error.
		err = walkDirFn(name, d, err)
		if err != nil {
			if err == fs.SkipDir && d.IsDir() {
				err = nil
			}
			return err
		}
	}

	for _, dir := range dirs {
		name1 := path.Join(name, dir.Name())
		if err := walkDir2(name1, dir, walkDirFn, depth); err != nil {
			if err == fs.SkipDir {
				break
			}
			return err
		}
	}
	return nil
}

func WalkDir2(path string, fn fs.WalkDirFunc) error {
	info, err := os.Stat(path)
	if err != nil {
		err = fn(info.Name(), nil, err)
	} else {
		err = walkDir2(path, fs.FileInfoToDirEntry(info), fn, 0)
	}
	if err == fs.SkipDir || err == fs.SkipAll {
		return nil
	}
	return err
}
