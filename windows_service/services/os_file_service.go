package services

import (
	"general/services"
	"general/utilities"
	"os"
	"path/filepath"
	"sync"
)

type oSFileService struct {
	mutex sync.Mutex
}

var instanceOSFileService = &oSFileService{}

func (oSFS *oSFileService) ReadString(filename string) (string, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	exePath, errorExePath := os.Executable()
	if errorExePath != nil {
		return errorExePath
	}
	bytes, error := os.ReadFile(utilities.GetNewStrIfNotHasPathSeparators(filename, filepath.Join(filepath.Dir(exePath), filename)))
	if error != nil {
		return nil, error
	}
	return string(bytes), nil
}

func (oSFS *oSFileService) WriteString(filename string, str string) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	exePath, errorExePath := os.Executable()
	if errorExePath != nil {
		return errorExePath
	}
	newFilename := utilities.GetNewStrIfNotHasPathSeparators(filename, filepath.Join(filepath.Dir(exePath), filename))
	file, error := os.OpenFile(newFilename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	defer file.close()
	if error != nil && os.IsExist(error) {
		return error
	}
	if error != nil && os.IsNotExist(error) {
		return os.WriteFile(newFilename, []byte{}, 0666)
	}
	_, newError := file.WriteString(str)
	return newError
}

func InstanceOSFileService() services.IFileService {
	return instanceOSFileService
}
