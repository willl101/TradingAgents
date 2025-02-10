package localServiceUtil

import (
	"code.byted.org/gopkg/jsonx"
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

type OutError struct {
	ErrCode string
	ErrMsg  string
}

func ConvertErrorDetails2Error(errorDetailsList ...*ErrorDetails) error {
	if len(errorDetailsList) == 0 {
		return nil
	}

	errMap := make(map[string]OutError)

	for _, errorDetails := range errorDetailsList {
		if errorDetails != nil && errorDetails.errorMap != nil {
			for key, errDetail := range errorDetails.errorMap {
				outCode := ConvertInnerToOut(errDetail.ErrorCode())
				outMessage := GenOutMsg(outCode, errDetail.Error())
				errMap[key] = OutError{ErrCode: outCode, ErrMsg: outMessage}
			}
		}
	}

	if len(errMap) == 0 {
		return nil
	}

	return NewCommonError(OpPartialFailure, jsonx.ToString(errMap), PartialFailure)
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
