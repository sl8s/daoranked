package services

import (
	"encoding/json"
	"general/services"
	"general/utilities"
	"github.com/clbanning/mxj/v2"
	"os"
	"sync"
)

type oSFileService struct {
	mutex sync.Mutex
}

var instanceOSFileService = &oSFileService{}

func (oSFS *oSFileService) GetBytes(source string, filename string) ([]byte, error) {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	bytes, errorRF := os.ReadFile(filename)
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
	bytes, errorRF := os.ReadFile(filename)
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
	bytes, errorRF := os.ReadFile(filename)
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
	bytes, errorRF := os.ReadFile(filename)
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
	bytes, errorRF := os.ReadFile(filename)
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
	file, errorOF := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if errorOF != nil {
		return errorOF
	}
	defer file.Close()
	fileInfo, errorStatByFile := file.Stat()
	if errorStatByFile != nil {
		return errorStatByFile
	}
	_, errorWSByFile := file.WriteString(utilities.GetStringFromSizeAndStr(fileInfo.Size(), str))
	if errorWSByFile != nil {
		return errorWSByFile
	}
	errorSyncByFile := file.Sync()
	if errorSyncByFile != nil {
		return errorSyncByFile
	}
	return nil
}

func (oSFS *oSFileService) WriteJSON(source string, filename string, m map[string]interface{}) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	bytesM, errorJSON := json.Marshal(m)
	if errorJSON != nil {
		return errorJSON
	}
	errorWF := os.WriteFile(filename, bytesM, 0666)
	if errorWF != nil {
		return errorWF
	}
	return nil
}

func (oSFS *oSFileService) WriteJSONs(source string, filename string, ms []map[string]interface{}) error {
	oSFS.mutex.Lock()
	defer oSFS.mutex.Unlock()
	bytesMs, errorJSON := json.Marshal(ms)
	if errorJSON != nil {
		return errorJSON
	}
	errorWF := os.WriteFile(filename, bytesMs, 0666)
	if errorWF != nil {
		return errorWF
	}
	return nil
}

func InstanceOSFileService() services.IOSFileService {
	return instanceOSFileService
}
