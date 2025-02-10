package localServiceUtil

import (
	"encoding/json"
)

type CommonError struct {
	errCode    int32
	errMsg     string
	outErrCode string
}

func NewCommonError(errCode int32, errMsg string, outErrCode string) *CommonError {
	return &CommonError{
		errCode:    errCode,
		errMsg:     errMsg,
		outErrCode: outErrCode,
	}
}

func (err CommonError) Error() string {
	return err.errMsg
}

func (err CommonError) OutErrCode() string {
	return err.outErrCode
}

func (err CommonError) ErrorCode() int32 {
	return err.errCode
}

func ThrowError(innerErrCode int32, errMsg string) error {
	return &CommonError{errCode: innerErrCode, errMsg: errMsg, outErrCode: ConvertInnerToOut(innerErrCode)}
}

func ThrowCommonError(innerErrCode int32, errMsg string) *CommonError {
	return &CommonError{errCode: innerErrCode, errMsg: errMsg, outErrCode: ConvertInnerToOut(innerErrCode)}
}

type ErrorDetails struct {
	errorMap map[string]CommonError
}

func ConvertErrorDetails2Error(errorDetailsList ...*ErrorDetails) error {
	if len(errorDetailsList) == 0 {
		return nil
	}

	errMap := make(map[string]CommonError)

	for _, errorDetails := range errorDetailsList {
		if errorDetails != nil && errorDetails.errorMap != nil {
			for key, errDetail := range errorDetails.errorMap {
				errMap[key] = errDetail
			}
		}
	}

	if len(errMap) == 0 {
		return nil
	}

	// 使用 json.Marshal 将错误信息合并成一个 JSON 对象格式的字符串
	combinedMessage, err := json.Marshal(errMap)
	if err != nil {
		return ThrowCommonError(OpInternalError, "Failed to marshal error details to JSON")
	}

	return NewCommonError(OpPartialFailure, string(combinedMessage), PartialFailure)
}

func (e *ErrorDetails) AddError(key string, innerErrCode int32, errMsg string) {
	if e.errorMap == nil {
		e.errorMap = make(map[string]CommonError)
	}
	commonError := ThrowCommonError(innerErrCode, errMsg)
	e.errorMap[key] = *commonError
}

func (e *ErrorDetails) HasError() bool {
	return e != nil && len(e.errorMap) > 0
}
