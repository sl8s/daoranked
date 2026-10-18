package services

import (
	"fmt"
	"general/services"
	"github.com/imroc/req/v3"
	"github.com/sl8s/smv/packages/smvgo/v2"
)

type reqRESTAPIService struct {
	client *req.Client
}

var instanceReqRESTAPIService = &reqRESTAPIService{client: req.C()}

func (rRESTAPIS *reqRESTAPIService) Get(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	rRESTAPIS.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	response, errorGet := request.Get(url)
	if errorGet != nil {
		return nil, errorGet
	}
	if !(response.IsSuccessState()) {
		return nil, smvgo.NewNetworkErrorFromSourceAndStatusCode(source, response.GetStatusCode())
	}
	if len(response.Bytes()) <= 0 {
		return map[string]interface{}{}, nil
	}
	var m map[string]interface{}
	errorUJ := response.UnmarshalJson(&m)
	if errorUJ != nil {
		return nil, errorUJ
	}
	return m, nil
}

func (rRESTAPIS *reqRESTAPIService) Post(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	rRESTAPIS.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	errorBodyJsonMarshal := rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(source, request, body)
	if errorBodyJsonMarshal != nil {
		return nil, errorBodyJsonMarshal
	}
	errorFormDataForFile := rRESTAPIS.setFormDataForFileInRequestIfExistsFromBody(source, request, body)
	if errorFormDataForFile != nil {
		return nil, errorFormDataForFile
	}
	errorFileBytesForFile := rRESTAPIS.setFileBytesForFileInRequestIfExistsFromBody(source, request, body)
	if errorFileBytesForFile != nil {
		return nil, errorFileBytesForFile
	}
	response, errorPost := request.Post(url)
	if errorPost != nil {
		return nil, errorPost
	}
	if !(response.IsSuccessState()) {
		return nil, smvgo.NewNetworkErrorFromSourceAndStatusCode(source, response.GetStatusCode())
	}
	if len(response.Bytes()) <= 0 {
		return map[string]interface{}{}, nil
	}
	var m map[string]interface{}
	errorUJ := response.UnmarshalJson(&m)
	if errorUJ != nil {
		return nil, errorUJ
	}
	return m, nil
}

func (rRESTAPIS *reqRESTAPIService) Delete(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	rRESTAPIS.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	errorBodyJsonMarshal := rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(source, request, body)
	if errorBodyJsonMarshal != nil {
		return nil, errorBodyJsonMarshal
	}
	response, errorDelete := request.Delete(url)
	if errorDelete != nil {
		return nil, errorDelete
	}
	if !(response.IsSuccessState()) {
		return nil, smvgo.NewNetworkErrorFromSourceAndStatusCode(source, response.GetStatusCode())
	}
	if len(response.Bytes()) <= 0 {
		return map[string]interface{}{}, nil
	}
	var m map[string]interface{}
	errorUJ := response.UnmarshalJson(&m)
	if errorUJ != nil {
		return nil, errorUJ
	}
	return m, nil
}

func (rRESTAPIS *reqRESTAPIService) setHeadersInRequestIfExistsFromHeaders(request *req.Request, headers map[string]string) {
	if len(headers) <= 0 {
		return
	}
	request.SetHeaders(headers)
}

func (rRESTAPIS *reqRESTAPIService) setPathParamsInRequestIfExistsFromPathParams(request *req.Request, pathParams map[string]string) {
	if len(pathParams) <= 0 {
		return
	}
	request.SetPathParams(pathParams)
}

func (rRESTAPIS *reqRESTAPIService) setQueryParamsInRequestIfExistsFromQueryParams(request *req.Request, queryParams map[string]string) {
	if len(queryParams) <= 0 {
		return
	}
	request.SetQueryParams(queryParams)
}

func (rRESTAPIS *reqRESTAPIService) setBodyJsonMarshalInRequestIfExistsFromBody(source string, request *req.Request, body map[string]any) error {
	bodyJson, existsBodyJson := body["body_json"]
	if !existsBodyJson {
		return nil
	}
	mapBodyJson, existsMapBodyJson := bodyJson.(map[string]any)
	if !existsMapBodyJson {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) bodyJson",
		)
	}
	request.SetBodyJsonMarshal(mapBodyJson)
	return nil
}

func (rRESTAPIS *reqRESTAPIService) setFormDataForFileInRequestIfExistsFromBody(source string, request *req.Request, body map[string]any) error {
	formDataForFile, existsFormDataForFile := body["form_data_for_file"]
	if !existsFormDataForFile {
		return nil
	}
	mapFormDataForFile, existsMapFormDataForFile := formDataForFile.(map[string]string)
	if !existsMapFormDataForFile {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]string (type data) formDataForFile",
		)
	}
	request.SetFormData(mapFormDataForFile)
	return nil
}

func (rRESTAPIS *reqRESTAPIService) setFileBytesForFileInRequestIfExistsFromBody(source string, request *req.Request, body map[string]any) error {
	fileBytesForFile, existsFileBytesForFile := body["file_bytes_for_file"]
	if !existsFileBytesForFile {
		return nil
	}
	mapFileBytesForFile, existsMapFileBytesForFile := fileBytesForFile.(map[string]any)
	if !existsMapFileBytesForFile {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists map[string]any (type data) fileBytesForFile",
		)
	}
	filename, existsFilename := mapFileBytesForFile["filename"]
	if !existsFilename {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key filename in the mapFileBytesForFile: %v", mapFileBytesForFile),
		)
	}
	strFilename, existsStrFilename := filename.(string)
	if !existsStrFilename {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists string (type data) filename",
		)
	}
	bytesFile, existsBytesFile := mapFileBytesForFile["bytes_file"]
	if !existsBytesFile {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("not exists key bytes_file in the mapFileBytesForFile: %v", mapFileBytesForFile),
		)
	}
	bBytesFile, existsBytesFile := bytesFile.([]byte)
	if !existsBytesFile {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"not exists []byte (type data) bytesFile",
		)
	}
	request.SetFileBytes("file", strFilename, bBytesFile)
	return nil
}

func DisposeToReqRESTAPIService() {
	instanceReqRESTAPIService.client.CloseIdleConnections()
}

func InstanceReqRESTAPIService() services.IRESTAPIService {
	return instanceReqRESTAPIService
}
