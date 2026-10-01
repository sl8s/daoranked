package services

import (
	"encoding/json"
	"fmt"
	"general/services"
	"general/utilities"
	"github.com/clbanning/mxj/v2"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"os"
	"path/filepath"
	"sync"
)

type oSFileService struct {
	mutex sync.Mutex
}

var instanceOSFileService = &oSFileService{}

func (oSFS *oSFileService) GetBytes(source string, filename string) ([]byte, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilename(filename)
	if errorDF != nil {
		return []byte{}, errorDF
	}
	bytes, errorRF := os.ReadFile(df)
	if errorRF != nil {
		return []byte{}, errorRF
	}
	if len(bytes) <= 0 {
		return []byte{}, nil
	}
	return bytes, nil
}

func (oSFS *oSFileService) ReadString(source string, filename string) (string, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilename(filename)
	if errorDF != nil {
		return "", errorDF
	}
	bytes, errorRF := os.ReadFile(df)
	if errorRF != nil {
		return "", errorRF
	}
	if len(bytes) <= 0 {
		return "", nil
	}
	return string(bytes), nil
}

func (oSFS *oSFileService) ReadJSON(source string, filename string) (map[string]interface{}, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilenameAndCheckFileformat(source, filename, ".json")
	if errorDF != nil {
		return nil, errorDF
	}
	bytes, errorRF := os.ReadFile(df)
	if errorRF != nil {
		return nil, errorRF
	}
	if len(bytes) <= 0 {
		return map[string]interface{}{}, nil
	}
	var m map[string]interface{}
	errorJSON := json.Unmarshal(bytes, &m)
	if errorJSON != nil {
		return nil, errorJSON
	}
	return m, nil
}

func (oSFS *oSFileService) ReadJSONs(source string, filename string) ([]map[string]interface{}, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilenameAndCheckFileformat(source, filename, ".json")
	if errorDF != nil {
		return nil, errorDF
	}
	bytes, errorRF := os.ReadFile(df)
	if errorRF != nil {
		return nil, errorRF
	}
	if len(bytes) <= 0 {
		return []map[string]interface{}{}, nil
	}
	var ms []map[string]interface{}
	errorJSON := json.Unmarshal(bytes, &ms)
	if errorJSON != nil {
		return nil, errorJSON
	}
	return ms, nil
}

func (oSFS *oSFileService) ReadXML(source string, filename string) (map[string]interface{}, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilenameAndCheckFileformat(source, filename, ".xml")
	if errorDF != nil {
		return nil, errorDF
	}
	bytes, errorRF := os.ReadFile(df)
	if errorRF != nil {
		return nil, errorRF
	}
	if len(bytes) <= 0 {
		return map[string]interface{}{}, nil
	}
	mapByMxj, errorXMLByMxj := mxj.NewMapXml(bytes)
	if errorXMLByMxj != nil {
		return nil, errorXMLByMxj
	}
	bytesJSONByMxj, errorJSONByMxj := mapByMxj.Json()
	if errorJSONByMxj != nil {
		return nil, errorJSONByMxj
	}
	var m map[string]interface{}
	errorJSON := json.Unmarshal(bytesJSONByMxj, &m)
	if errorJSON != nil {
		return nil, errorJSON
	}
	return m, nil
}

func (oSFS *oSFileService) AppendString(source string, filename string, str string) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilename(filename)
	if errorDF != nil {
		return errorDF
	}
	file, errorOF := os.OpenFile(df, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if errorOF != nil {
		return errorOF
	}
	defer file.Close()
	fileInfo, errorStatByFile := file.Stat()
	if errorStatByFile != nil {
		return errorStatByFile
	}
	if fileInfo.Size() <= 0 {
		return os.WriteFile(df, []byte(fmt.Sprintf("%s", str)), 0666)
	}
	_, errorWSByFile := file.WriteString(fmt.Sprintf("\n%s", str))
	if errorWSByFile != nil {
		return errorWSByFile
	}
	return file.Sync()
}

func (oSFS *oSFileService) WriteJSON(source string, filename string, m map[string]interface{}) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilenameAndCheckFileformat(source, filename, ".json")
	if errorDF != nil {
		return errorDF
	}
	bytesM, errorJSON := json.Marshal(m)
	if errorJSON != nil {
		return errorJSON
	}
	return os.WriteFile(df, []byte(string(bytesM)), 0666)
}

func (oSFS *oSFileService) WriteJSONs(source string, filename string, ms []map[string]interface{}) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	df, errorDF := oSFS.determiningFilenameAndCheckFileformat(source, filename, ".json")
	if errorDF != nil {
		return errorDF
	}
	bytesMs, errorJSON := json.Marshal(ms)
	if errorJSON != nil {
		return errorJSON
	}
	return os.WriteFile(df, []byte(string(bytesMs)), 0666)
}

func (oSFS *oSFileService) determiningFilenameAndCheckFileformat(source string, filename string, fileformat string) (string, error) {
	df, error := oSFS.determiningFilename(filename)
	if error != nil {
		return "", error
	}
	if utilities.NotHasSuffixFromStrAndSuffix(df, fileformat) {
		return "", smvgo.NewLocalError(source, smvgo.DeveloperByEnumGuilty(), fmt.Sprintf("Filename: %s - Fileformat: %s", df, fileformat))
	}
	return df, nil
}

func (oSFS *oSFileService) determiningFilename(filename string) (string, error) {
	if utilities.HasPathSeparatorsFromStr(filename) {
		return filename, nil
	}
	exePath, errorExePath := os.Executable()
	if errorExePath != nil {
		return "", errorExePath
	}
	return filepath.Join(filepath.Dir(exePath), filename), nil
}

func InstanceOSFileService() services.IFileService {
	return instanceOSFileService
}
