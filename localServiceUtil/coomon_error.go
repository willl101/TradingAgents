package localServiceUtil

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
