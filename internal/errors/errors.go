package errors

import "fmt"

type FileError struct {
	Op   string
	Path string
	Err  error
}

func (e *FileError) Error() string {
	return fmt.Sprintf("erreur lors de '%s' sur '%s': %v", e.Op, e.Path, e.Err)
}

func NewFileError(op, path string, err error) *FileError {
	return &FileError{
		Op:   op,
		Path: path,
		Err:  err,
	}
}

func IsPermissionError(err error) bool {
	if fileErr, ok := err.(*FileError); ok {
		return isPermissionError(fileErr.Err)
	}
	return isPermissionError(err)
}

func isPermissionError(err error) bool {
	return err != nil && (err.Error() == "permission denied" || err.Error() == "access denied")
}
