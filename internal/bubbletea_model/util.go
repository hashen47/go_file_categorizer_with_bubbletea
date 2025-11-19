package bubbletea_model

import (
	"io"
	"os"
	"path"
	"errors"
	"strings"
	"path/filepath"
)

func create_dirs(dst, output_dir string) error {
	// create output_dir
	output_dir_path := path.Join(dst, output_dir)
	if _, err := os.Stat(output_dir_path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err = os.Mkdir(output_dir_path, 0o775); err != nil {
				return err
			}
		}
	}
	
	// create sub folders
	for _, extAndDir := range extAndDirs {
		dir_path := path.Join(output_dir_path, extAndDir.dir)
		if _, err := os.Stat(dir_path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				if err = os.Mkdir(dir_path, 0o775); err != nil {
					return err
				}
			}
		}

		for _, subExtAndDir := range extAndDir.sub {
			sub_dir_path := path.Join(dir_path, subExtAndDir.dir) 
			if _, err := os.Stat(sub_dir_path); err != nil {
				if errors.Is(err, os.ErrNotExist) {
					if err = os.Mkdir(sub_dir_path, 0o775); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

func list_files_and_dirs(src string, entry_store *[]DirEntryWrapper) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		entry_wrapper := DirEntryWrapper{
			entry    : entry,
			is_copied: false,
		}
		entry_wrapper.errs = make([]error, 0)
		*entry_store       = append(*entry_store, entry_wrapper)
	}

	return nil
}

func copy_file_or_directory(entry_index *int, entry_wrappers *[]DirEntryWrapper, src string, dst string, output_dir string) error {
	entry_wrapper := (*entry_wrappers)[*entry_index]
	*entry_index++

	if entry_wrapper.entry.IsDir() {
		root_path := path.Join(src, entry_wrapper.entry.Name())
		err := filepath.Walk(root_path, func (p string, info os.FileInfo, err error) error {
			if err != nil {
				return ErrEntryDirCopyFailed{path: p, err: err}
			}

			if info.IsDir() {
				dir_path := path.Join(dst, output_dir, get_dir_according_to_extension("directory"), strings.TrimPrefix(p, src))
				err := os.Mkdir(dir_path, 0o775)
				if err != nil {
					return ErrEntryDirCopyFailed{path: p, err: err}
				}
				return nil
			}

			src_filepath := p
			dst_filepath := path.Join(dst, output_dir, get_dir_according_to_extension("directory"), strings.TrimPrefix(p, src))

			dst_file, err := os.Create(dst_filepath)
			if err != nil {
				return ErrEntryDirCopyFailed{path: p, err: err}
			}

			src_file, err := os.Open(src_filepath)
			if err != nil {
				return ErrEntryDirCopyFailed{path: p, err: err}
			}

			_, err = io.Copy(dst_file, src_file)
			if err != nil {
				return ErrEntryDirCopyFailed{path: p, err: err}
			}

			return  nil
		})

		if err != nil {
			return err
		}

		return nil
	} else {
		src_filepath, dst_filepath := get_src_and_dst_filepaths(src, dst, output_dir, &entry_wrapper) 

		dst_file, err := os.Create(dst_filepath)
		if err != nil {
			return ErrEntryDirCopyFailed{path: src_filepath, err: err}
		}

		src_file, err := os.Open(src_filepath)
		if err != nil {
			return ErrEntryDirCopyFailed{path: src_filepath, err: err}
		}

		_, err = io.Copy(dst_file, src_file)
		if err != nil {
			return ErrEntryDirCopyFailed{path: src_filepath, err: err}
		}
	}

	return nil
}

func get_src_and_dst_filepaths(src, dst, output_dir string, entry_wrapper *DirEntryWrapper) (string, string) {
	output_dir_path := path.Join(dst, output_dir)
	ext             := filepath.Ext(entry_wrapper.entry.Name())
	src_filepath    := path.Join(src, entry_wrapper.entry.Name())
	dst_filepath    := path.Join(output_dir_path, get_dir_according_to_extension(ext), entry_wrapper.entry.Name())
	return src_filepath, dst_filepath
}

func get_dir_according_to_extension(ext string) string {
	ext = strings.TrimPrefix(ext, ".")
	for _, extDir := range extAndDirs {
		if strings.Compare(extDir.ext, "") != 0 && strings.Compare(extDir.ext, ext) == 0 {
			return extDir.dir
		}
		for _, subExtDir := range extDir.sub {
			if strings.Compare(subExtDir.ext, ext) == 0 {
				return path.Join(extDir.dir , subExtDir.dir)
			}
		}
	}
	return "OTHERS"
}

func is_path_exists(p string) bool {
	if _, err := os.Stat(p); err != nil {
		return false
	}
	return true
}

func is_output_dir_valid(output_dir string) bool {
	output_dir = strings.Trim(output_dir, " ")
	if strings.Compare(output_dir, "") == 0 {
		return false
	}
	return true
}
