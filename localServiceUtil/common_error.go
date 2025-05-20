package localServiceUtil

import (
	"sync"

	"code.byted.org/gopkg/jsonx"
)

// CommonError represents a standardized error structure for the local service
type CommonError struct {
	ErrCode    int32  // Internal error code
	ErrMsg     string // Error message
	OutErrCode string // External error code
}

// NewCommonError creates a new CommonError instance
func NewCommonError(errCode int32, errMsg string, outErrCode string) *CommonError {
	return &CommonError{
		ErrCode:    errCode,
		ErrMsg:     errMsg,
		OutErrCode: outErrCode,
	}
}

// Error implements the error interface
func (err CommonError) Error() string {
	return err.ErrMsg
}

// GetOutErrCode returns the external error code
func (err CommonError) GetOutErrCode() string {
	return err.OutErrCode
}

// GetErrCode returns the internal error code
func (err CommonError) GetErrCode() int32 {
	return err.ErrCode
}

// ThrowError creates a new error with the given error code and message
func ThrowError(innerErrCode int32, errMsg string) error {
	return &CommonError{ErrCode: innerErrCode, ErrMsg: errMsg, OutErrCode: ConvertInnerToOut(innerErrCode)}
}

// ThrowCommonError creates a new CommonError with the given error code and message
func ThrowCommonError(innerErrCode int32, errMsg string) *CommonError {
	return &CommonError{ErrCode: innerErrCode, ErrMsg: errMsg, OutErrCode: ConvertInnerToOut(innerErrCode)}
}

// ErrorDetails is a thread-safe structure for managing multiple errors
type ErrorDetails struct {
	sync.RWMutex
	errorMap map[string]CommonError
}

// OutError represents an external error structure
type OutError struct {
	ErrCode string
	ErrMsg  string
}

// ConvertErrorDetails2Error converts ErrorDetails to a CommonError
func ConvertErrorDetails2Error(errorDetailsList ...*ErrorDetails) error {
	if len(errorDetailsList) == 0 {
		return nil
	}

	errMap := make(map[string]OutError)

	for _, errorDetails := range errorDetailsList {
		if errorDetails != nil {
			errorDetails.RLock()
			if errorDetails.errorMap != nil {
				for key, errDetail := range errorDetails.errorMap {
					outCode := ConvertInnerToOut(errDetail.GetErrCode())
					outMessage := GenOutMsg(outCode, errDetail.Error())
					errMap[key] = OutError{ErrCode: outCode, ErrMsg: outMessage}
				}
			}
			errorDetails.RUnlock()
		}
	}

	if len(errMap) == 0 {
		return nil
	}

	return NewCommonError(OpPartialFailure, jsonx.ToString(errMap), PartialFailure)
}

// AddError adds a new error to the ErrorDetails
func (e *ErrorDetails) AddError(key string, innerErrCode int32, errMsg string) {
	e.Lock()
	defer e.Unlock()

	if e.errorMap == nil {
		e.errorMap = make(map[string]CommonError)
	}
	commonError := ThrowCommonError(innerErrCode, errMsg)
	e.errorMap[key] = *commonError
}

// HasError checks if there are any errors in the ErrorDetails
func (e *ErrorDetails) HasError() bool {
	e.RLock()
	defer e.RUnlock()
	return e != nil && len(e.errorMap) > 0
}
