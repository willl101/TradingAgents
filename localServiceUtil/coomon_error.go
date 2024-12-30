package localServiceUtil

import (
	"encoding/json"
	"fmt"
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

	errMsgMap := make(map[string]string)
	outErrCodeMap := make(map[string]string)

	for _, errorDetails := range errorDetailsList {
		if errorDetails != nil && errorDetails.errorMap != nil {
			for key, err := range errorDetails.errorMap {
				errMsgMap[key] = fmt.Sprintf("%d: %s", err.ErrorCode(), err.Error())
				outErrCodeMap[key] = err.OutErrCode()
			}
		}
	}

	if len(errMsgMap) == 0 {
		return nil
	}

	errMsgJSON, err := json.Marshal(errMsgMap)
	if err != nil {
		return NewCommonError(OpInternalError, fmt.Sprintf(`{"error":"Failed to marshal errMsg: %s"}`, err.Error()), "internal_error")
	}

	outErrCodeJSON, err := json.Marshal(outErrCodeMap)
	if err != nil {
		return NewCommonError(OpInternalError, fmt.Sprintf(`{"error":"Failed to marshal errMsg: %s"}`, err.Error()), "internal_error")
	}

	return NewCommonError(PartialSuccess, string(errMsgJSON), string(outErrCodeJSON))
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
