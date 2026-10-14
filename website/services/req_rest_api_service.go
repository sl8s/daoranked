package services

import (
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

func (rRESTAPIS *reqRESTAPIService) Post(source string, url string, headers map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
	rRESTAPIS.setFormDataForFileInRequestIfExistsFromBody(request, body)
	rRESTAPIS.setFileBytesForFileInRequestIfExistsFromBody(request, body)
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

func (rRESTAPIS *reqRESTAPIService) Delete(source string, url string, headers map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := rRESTAPIS.client.R()
	rRESTAPIS.setHeadersInRequestIfExistsFromHeaders(request, headers)
	rRESTAPIS.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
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

func (rRESTAPIS *reqRESTAPIService) setBodyJsonMarshalInRequestIfExistsFromBody(request *req.Request, body map[string]any) {
	bodyJson, existsBodyJson := body["body_json"]
	if !existsBodyJson {
		return
	}
	request.SetBodyJsonMarshal(bodyJson)
}

func (rRESTAPIS *reqRESTAPIService) setFormDataForFileInRequestIfExistsFromBody(request *req.Request, body map[string]any) {
	formDataForFile, existsFormDataForFile := body["form_data_for_file"]
	if !existsFormDataForFile {
		return
	}
	request.SetFormData(formDataForFile.(map[string]string))
}

func (rRESTAPIS *reqRESTAPIService) setFileBytesForFileInRequestIfExistsFromBody(request *req.Request, body map[string]any) {
	fileBytesForFile, existsFileBytesForFile := body["file_bytes_for_file"]
	if !existsFileBytesForFile {
		return
	}
	mFBFF := fileBytesForFile.(map[string]any)
	request.SetFileBytes("file", mFBFF["filename"].(string), mFBFF["bytes_file"].([]byte))
}

func InstanceReqRESTAPIService() services.IRESTAPIService {
	return instanceReqRESTAPIService
}

func CloseToReqRESTAPIService() {
	instanceReqRESTAPIService.client.CloseIdleConnections()
}
