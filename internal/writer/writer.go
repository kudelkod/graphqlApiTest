package writer

import (
	"os"
)

type FileRepository struct{}

func NewFileWriter() *FileRepository {
	return &FileRepository{}
}

func (r *FileRepository) SaveYMLFile(data []byte, filename string) error {
	return os.WriteFile(filename, data, 0644)
}
