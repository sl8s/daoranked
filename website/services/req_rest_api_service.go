package services

import (
	"fmt"
	"general/services"
	"github.com/imroc/req/v3"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"io"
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
	defer response.Body.Close()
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

func (rRESTAPIS *reqRESTAPIService) GetImage(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	rRESTAPIS.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	response, errorGet := request.Get(url)
	if errorGet != nil {
		return nil, errorGet
	}
	defer response.Body.Close()
	if !(response.IsSuccessState()) {
		return nil, smvgo.NewNetworkErrorFromSourceAndStatusCode(source, response.GetStatusCode())
	}
	contentType, existsContentType := response.Header["Content-Type"]
	if !existsContentType {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("Key 'content-type' not exists in the map 'response.Header': %v", response.Header),
		)
	}
	if len(contentType) <= 0 {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"'contentType' <= 0",
		)
	}
	bytesFile, errorReadAll := io.ReadAll(response.Body)
	if errorReadAll != nil {
		return nil, errorReadAll
	}
	return map[string]any{
		"content_type": contentType[0],
		"bytes_file":   bytesFile,
	}, nil
}

func (rRESTAPIS *reqRESTAPIService) Post(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	rRESTAPIS.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
	response, errorPost := request.Post(url)
	if errorPost != nil {
		return nil, errorPost
	}
	defer response.Body.Close()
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
	rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
	response, errorDelete := request.Delete(url)
	if errorDelete != nil {
		return nil, errorDelete
	}
	defer response.Body.Close()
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

func (rRESTAPIS *reqRESTAPIService) PostFileAppWrite(source string, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	request.SetFormData(formData)
	request.SetFileBytes("file", filename, bytesFile)
	response, errorPost := request.Post(url)
	if errorPost != nil {
		return nil, errorPost
	}
	defer response.Body.Close()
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

func (rRESTAPIS *reqRESTAPIService) setBodyJsonMarshalInRequestIfExistsFromBody(request *req.Request, body map[string]any) {
	if len(body) <= 0 {
		return
	}
	request.SetBodyJsonMarshal(body)
}

func DisposeToReqRESTAPIService() {
	instanceReqRESTAPIService.client.CloseIdleConnections()
}

func InstanceReqRESTAPIService() services.IReqRESTAPIService {
	return instanceReqRESTAPIService
}
