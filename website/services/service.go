package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"general/services"
	"general/utilities"
	"github.com/clbanning/mxj/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/imroc/req/v3"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/sl8s/smv/packages/smvgo/v2"
	"github.com/zach-klippenstein/goregen"
	"io"
	"os"
	"regexp"
	"strconv"
	"sync"
	"time"
	"uuid"
)

type service struct {
	mutexForAllFiles sync.Mutex
	jWTSecretKey     string
	dB               *sqlx.DB
	clientByReq      *req.Client
}

var instanceService *service

func (s *service) GenerateFromPattern(source string, pattern string) (string, error) {
	generatedStr, errorGenerateStr := regen.Generate(pattern)
	if errorGenerateStr != nil {
		return "", errorGenerateStr
	}
	return generatedStr, nil
}

func (s *service) HasMatchedFromIdAndPattern(source string, id string, pattern string) (bool, error) {
	hasMatched, errorMatche := regexp.MatchString(pattern, id)
	if errorMatche != nil {
		return false, errorMatche
	}
	return hasMatched, nil
}

func (s *service) Encode(source string, payload map[string]any) (string, error) {
	if len(payload) <= 0 {
		return "", smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("Payload is empty: %v", payload),
		)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims(payload))
	tokenString, errorSignedString := token.SignedString([]byte(s.jWTSecretKey))
	if errorSignedString != nil {
		return "", errorSignedString
	}
	return tokenString, nil
}

func (s *service) Decode(source string, token string) (map[string]any, error) {
	if token == "" {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			fmt.Sprintf("Token is empty: %s", token),
		)
	}
	parsedToken, errorParse := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.jWTSecretKey), nil
	})
	if errorParse != nil {
		return nil, errorParse
	}
	if !(parsedToken.Valid) {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.UserByEnumGuilty(),
			"Token is invalid or expired",
		)
	}
	mapClaims, existsMapClaims := parsedToken.Claims.(jwt.MapClaims)
	if !existsMapClaims {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"Not exists jwt.MapClaims (type data) mapClaims",
		)
	}
	return map[string]any(mapClaims), nil
}

func (s *service) GetBytes(source string, filename string) ([]byte, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
	bytes, errorRF := os.ReadFile(filename)
	if errorRF != nil {
		return []byte{}, errorRF
	}
	if len(bytes) <= 0 {
		return []byte{}, nil
	}
	return bytes, nil
}

func (s *service) GetBytesFromReader(source string, reader io.Reader) ([]byte, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
	bytes, errorRA := io.ReadAll(reader)
	if errorRA != nil {
		return []byte{}, errorRA
	}
	if len(bytes) <= 0 {
		return []byte{}, nil
	}
	return bytes, nil
}

func (s *service) AppendString(source string, filename string, str string) error {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
	file, errorOF := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if errorOF != nil {
		return errorOF
	}
	defer file.Close()
	statByFile, errorStatByFile := file.Stat()
	if errorStatByFile != nil {
		return errorStatByFile
	}
	_, errorWSByFile := file.WriteString(utilities.GetStringFromSizeAndStr(statByFile.Size(), str))
	if errorWSByFile != nil {
		return errorWSByFile
	}
	errorSyncByFile := file.Sync()
	if errorSyncByFile != nil {
		return errorSyncByFile
	}
	return nil
}

func (s *service) ReadString(source string, filename string) (string, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
	bytes, errorRF := os.ReadFile(filename)
	if errorRF != nil {
		return "", errorRF
	}
	if len(bytes) <= 0 {
		return "", nil
	}
	return string(bytes), nil
}

func (s *service) WriteJSON(source string, filename string, m map[string]interface{}) error {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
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

func (s *service) ReadJSON(source string, filename string) (map[string]interface{}, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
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

func (s *service) WriteJSONs(source string, filename string, ms []map[string]interface{}) error {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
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

func (s *service) ReadJSONs(source string, filename string) ([]map[string]interface{}, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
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

func (s *service) ReadXML(source string, filename string) (map[string]interface{}, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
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

func (s *service) ReadXMLFromReader(source string, reader io.Reader) (map[string]interface{}, error) {
	s.mutexForAllFiles.Lock()
	defer s.mutexForAllFiles.Unlock()
	mapByMxj, errorXMLByMxj := mxj.NewMapXmlReader(reader)
	if errorXMLByMxj != nil && errorXMLByMxj == io.EOF {
		return map[string]interface{}{}, nil
	}
	if errorXMLByMxj != nil && errorXMLByMxj != io.EOF {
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

func (s *service) GenerateFromVersion(source string, version string) (string, error) {
	if version == "4" {
		return uuid.NewV4().String(), nil
	}
	if version == "7" {
		return uuid.NewV7().String(), nil
	}
	return "", smvgo.NewLocalError(
		source,
		smvgo.DeveloperByEnumGuilty(),
		fmt.Sprintf("version does not exist: %s", version),
	)
}

func (s *service) CheckVersionFromStrUUID(source string, strUUID string) (string, error) {
	parsed, errorParse := uuid.Parse(strUUID)
	if errorParse != nil {
		return "", errorParse
	}
	if parsed[6]>>4 == 4 {
		return "4", nil
	}
	if parsed[6]>>4 == 7 {
		return "7", nil
	}
	return "unknown", nil
}

func (s *service) Exec(source string, query string, args []any) error {
	_, err := s.dB.Exec(query, args...)
	return err
}

func (s *service) Row(source string, query string, args []any) (map[string]interface{}, error) {
	m := make(map[string]interface{})
	errorMS := s.dB.QueryRowx(query, args...).MapScan(m)
	if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
		return nil, errorMS
	}
	return m, nil
}

func (s *service) Execs(source string, query string, argss [][]any) error {
	tx, errorBegin := s.dB.Begin()
	if errorBegin != nil {
		return errorBegin
	}
	defer tx.Rollback()
	for _, args := range argss {
		_, errorTx := tx.Exec(query, args...)
		if errorTx != nil {
			return errorTx
		}
	}
	errorCommit := tx.Commit()
	if errorCommit != nil {
		return errorCommit
	}
	return nil
}

func (s *service) Rows(source string, query string, args []any) ([]map[string]interface{}, error) {
	rows, errorQ := s.dB.Queryx(query, args...)
	if errorQ != nil {
		return nil, errorQ
	}
	defer rows.Close()
	ms := make([]map[string]interface{}, 0)
	for rows.Next() {
		m := make(map[string]interface{})
		errorMS := rows.MapScan(m)
		if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
			return nil, errorMS
		}
		ms = append(ms, m)
	}
	errorR := rows.Err()
	if errorR != nil {
		return nil, errorR
	}
	return ms, nil
}

func (s *service) ExecContext(source string, ctx context.Context, query string, args []any) error {
	if ctx == nil {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func ExecContext",
		)
	}
	_, err := s.dB.ExecContext(ctx, query, args...)
	return err
}

func (s *service) RowContext(source string, ctx context.Context, query string, args []any) (map[string]interface{}, error) {
	if ctx == nil {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func RowContext",
		)
	}
	m := make(map[string]interface{})
	errorMS := s.dB.QueryRowxContext(ctx, query, args...).MapScan(m)
	if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
		return nil, errorMS
	}
	return m, nil
}

func (s *service) ExecsContext(source string, ctx context.Context, query string, argss [][]any) error {
	if ctx == nil {
		return smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func ExecsContext",
		)
	}
	tx, errorBegin := s.dB.BeginTx(ctx, nil)
	if errorBegin != nil {
		return errorBegin
	}
	defer tx.Rollback()
	for _, args := range argss {
		_, errorTx := tx.ExecContext(ctx, query, args...)
		if errorTx != nil {
			return errorTx
		}
	}
	errorCommit := tx.Commit()
	if errorCommit != nil {
		return errorCommit
	}
	return nil
}

func (s *service) RowsContext(source string, ctx context.Context, query string, args []any) ([]map[string]interface{}, error) {
	if ctx == nil {
		return nil, smvgo.NewLocalError(
			source,
			smvgo.DeveloperByEnumGuilty(),
			"ctx == nil. In the func RowsContext",
		)
	}
	rows, errorQ := s.dB.QueryxContext(ctx, query, args...)
	if errorQ != nil {
		return nil, errorQ
	}
	defer rows.Close()
	ms := make([]map[string]interface{}, 0)
	for rows.Next() {
		m := make(map[string]interface{})
		errorMS := rows.MapScan(m)
		if errorMS != nil && !(errors.Is(errorMS, sql.ErrNoRows)) {
			return nil, errorMS
		}
		ms = append(ms, m)
	}
	errorR := rows.Err()
	if errorR != nil {
		return nil, errorR
	}
	return ms, nil
}

func (s *service) Get(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]interface{}, error) {
	request := s.clientByReq.R()
	s.setHeadersInRequestIfExistsFromHeaders(request, headers)
	s.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	s.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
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

func (s *service) GetImage(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string) (map[string]any, error) {
	request := s.clientByReq.R()
	s.setHeadersInRequestIfExistsFromHeaders(request, headers)
	s.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	s.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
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

func (s *service) PostFileAppWrite(source string, url string, headers map[string]string, pathParams map[string]string, formData map[string]string, filename string, bytesFile []byte) (map[string]interface{}, error) {
	request := s.clientByReq.R()
	s.setHeadersInRequestIfExistsFromHeaders(request, headers)
	s.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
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

func (s *service) Delete(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := s.clientByReq.R()
	s.setHeadersInRequestIfExistsFromHeaders(request, headers)
	s.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	s.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	s.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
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

func (s *service) Post(source string, url string, headers map[string]string, pathParams map[string]string, queryParams map[string]string, body map[string]any) (map[string]interface{}, error) {
	request := s.clientByReq.R()
	s.setHeadersInRequestIfExistsFromHeaders(request, headers)
	s.setPathParamsInRequestIfExistsFromPathParams(request, pathParams)
	s.setQueryParamsInRequestIfExistsFromQueryParams(request, queryParams)
	s.setBodyJsonMarshalInRequestIfExistsFromBody(request, body)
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

func (s *service) setHeadersInRequestIfExistsFromHeaders(request *req.Request, headers map[string]string) {
	if len(headers) <= 0 {
		return
	}
	request.SetHeaders(headers)
}

func (s *service) setPathParamsInRequestIfExistsFromPathParams(request *req.Request, pathParams map[string]string) {
	if len(pathParams) <= 0 {
		return
	}
	request.SetPathParams(pathParams)
}

func (s *service) setQueryParamsInRequestIfExistsFromQueryParams(request *req.Request, queryParams map[string]string) {
	if len(queryParams) <= 0 {
		return
	}
	request.SetQueryParams(queryParams)
}

func (s *service) setBodyJsonMarshalInRequestIfExistsFromBody(request *req.Request, body map[string]any) {
	if len(body) <= 0 {
		return
	}
	request.SetBodyJsonMarshal(body)
}

func ErrorsIfNotExistsFromEnvs(envs []string) []error {
	errorsq := make([]error, 0)
	for _, env := range envs {
		_, existsEnv := os.LookupEnv(env)
		if existsEnv {
			continue
		}
		errorsq = append(errorsq, smvgo.NewLocalError("ErrorsIfNotExistsFromEnvs", smvgo.DeveloperByEnumGuilty(), fmt.Sprintf("Not exists env: %s", env)))
	}
	return errorsq
}

func InitToService(jWTSecretKey string, dBName string, dBURL string, strDBPool string) error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToService'",
		)
	}
	pool, errorAtoi := strconv.Atoi(strDBPool)
	if errorAtoi != nil {
		return smvgo.NewLocalError(
			"InitToService",
			smvgo.DeveloperByEnumGuilty(),
			"Pool is not a number",
		)
	}
	dB := sqlx.MustOpen(dBName, dBURL)
	dB.SetMaxOpenConns(pool)
	dB.SetMaxIdleConns(pool)
	dB.SetConnMaxLifetime(15 * time.Minute)
	instanceService = &service{
		jWTSecretKey: jWTSecretKey,
		dB:           dB,
		clientByReq:  req.C(),
	}
	return nil
}

func InitToServiceForParseQStoryXMLMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForParseQStoryXMLMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForParseQStoryXMLMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForUploadFilesMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForUploadFilesMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForUploadFilesMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForGoogleOAuthMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForGoogleOAuthMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForGoogleOAuthMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  req.C(),
	}
	return nil
}

func InitToServiceForKeepaliveSupabaseMain(dBName string, dBURL string, strDBPool string) error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForKeepaliveSupabaseMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForKeepaliveSupabaseMain'",
		)
	}
	pool, errorAtoi := strconv.Atoi(strDBPool)
	if errorAtoi != nil {
		return smvgo.NewLocalError(
			"InitToServiceForKeepaliveSupabaseMain",
			smvgo.DeveloperByEnumGuilty(),
			"Pool is not a number",
		)
	}
	dB := sqlx.MustOpen(dBName, dBURL)
	dB.SetMaxOpenConns(pool)
	dB.SetMaxIdleConns(pool)
	dB.SetConnMaxLifetime(15 * time.Minute)
	instanceService = &service{
		jWTSecretKey: "",
		dB:           dB,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForAppWriteAPIMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForAppWriteAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForAppWriteAPIMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  req.C(),
	}
	return nil
}

func InitToServiceForJWTMain(jWTSecretKey string) error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForJWTMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForJWTMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: jWTSecretKey,
		dB:           nil,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForCohereAPIMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForCohereAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForCohereAPIMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  req.C(),
	}
	return nil
}

func InitToServiceForDBMain(dBName string, dBURL string, strDBPool string) error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForDBMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForDBMain'",
		)
	}
	pool, errorAtoi := strconv.Atoi(strDBPool)
	if errorAtoi != nil {
		return smvgo.NewLocalError(
			"InitToServiceForDBMain",
			smvgo.DeveloperByEnumGuilty(),
			"Pool is not a number",
		)
	}
	dB := sqlx.MustOpen(dBName, dBURL)
	dB.SetMaxOpenConns(pool)
	dB.SetMaxIdleConns(pool)
	dB.SetConnMaxLifetime(15 * time.Minute)
	instanceService = &service{
		jWTSecretKey: "",
		dB:           dB,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForJsonipComAPIMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForJsonipComAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForJsonipComAPIMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  req.C(),
	}
	return nil
}

func InitToServiceForGenerateMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForGenerateMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForGenerateMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  nil,
	}
	return nil
}

func InitToServiceForFilesMain() error {
	if instanceService != nil {
		return smvgo.NewLocalError(
			"InitToServiceForFilesMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService != nil. Please not call func 'InitToServiceForFilesMain'",
		)
	}
	instanceService = &service{
		jWTSecretKey: "",
		dB:           nil,
		clientByReq:  nil,
	}
	return nil
}

func DisposeToService() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToService' before call func 'DisposeToService'",
		)
	}
	instanceService.jWTSecretKey = ""
	instanceService.clientByReq.CloseIdleConnections()
	return instanceService.dB.Close()
}

func DisposeToServiceForGoogleOAuthMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForGoogleOAuthMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForGoogleOAuthMain' before call func 'DisposeToServiceForGoogleOAuthMain'",
		)
	}
	instanceService.clientByReq.CloseIdleConnections()
	return nil
}

func DisposeToServiceForKeepaliveSupabaseMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForKeepaliveSupabaseMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForKeepaliveSupabaseMain' before call func 'DisposeToServiceForKeepaliveSupabaseMain'",
		)
	}
	return instanceService.dB.Close()
}

func DisposeToServiceForAppWriteAPIMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForAppWriteAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForAppWriteAPIMain' before call func 'DisposeToServiceForAppWriteAPIMain'",
		)
	}
	instanceService.clientByReq.CloseIdleConnections()
	return nil
}

func DisposeToServiceForJWTMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForJWTMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForJWTMain' before call func 'DisposeToServiceForJWTMain'",
		)
	}
	instanceService.jWTSecretKey = ""
	return nil
}

func DisposeToServiceForCohereAPIMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForCohereAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForCohereAPIMain' before call func 'DisposeToServiceForCohereAPIMain'",
		)
	}
	instanceService.clientByReq.CloseIdleConnections()
	return nil
}

func DisposeToServiceForDBMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForDBMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForDBMain' before call func 'DisposeToServiceForDBMain'",
		)
	}
	return instanceService.dB.Close()
}

func DisposeToServiceForJsonipComAPIMain() error {
	if instanceService == nil {
		return smvgo.NewLocalError(
			"DisposeToServiceForJsonipComAPIMain",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToServiceForJsonipComAPIMain' before call func 'DisposeToServiceForJsonipComAPIMain'",
		)
	}
	instanceService.clientByReq.CloseIdleConnections()
	return nil
}

func InstanceService() (services.IService, error) {
	if instanceService == nil {
		return nil, smvgo.NewLocalError(
			"InstanceService",
			smvgo.DeveloperByEnumGuilty(),
			"instanceService == nil. Please call func 'InitToService' before call func 'InstanceService'",
		)
	}
	return instanceService, nil
}
