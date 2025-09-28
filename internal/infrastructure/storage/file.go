package storage

import (
    "os"
    "path/filepath"
)

type FileStorage struct {
    baseDir string
}

func NewFileStorage(baseDir string) *FileStorage {
    os.MkdirAll(baseDir, 0755)
    return &FileStorage{baseDir: baseDir}
}

func (fs *FileStorage) Save(filename string, data []byte) (string, error) {
    filePath := filepath.Join(fs.baseDir, filename)
    dir := filepath.Dir(filePath)
    if err := os.MkdirAll(dir, 0755); err != nil {
        return "", err
    }
    
    file, err := os.Create(filePath)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    _, err = file.Write(data)
    return filePath, err
}

func (fs *FileStorage) Load(filePath string) ([]byte, error) {
    return os.ReadFile(filePath)
}

func (fs *FileStorage) Delete(filePath string) error {
    return os.Remove(filePath)
}

func (fs *FileStorage) Exists(filePath string) bool {
    _, err := os.Stat(filePath)
    return err == nil
}