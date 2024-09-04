package localServiceUtil

import (
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/base"
	"code.byted.org/tiktok/ttop_local_service_common.git/localServiceUtil"
	"errors"
)

type CommonError struct {
	errCode    int32
	errMsg     string
	outErrCode string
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

func GenBaseResp(err error) *base.BaseResp {
	if err == nil {
		return &base.BaseResp{
			StatusMessage: "success",
			StatusCode:    0,
		}
	}
	var ticketError CommonError
	if errors.As(err, &ticketError) {
		return &base.BaseResp{
			StatusCode:    ticketError.ErrorCode(),
			StatusMessage: ticketError.Error(),
		}
	}
	return &base.BaseResp{
		StatusCode:    localServiceUtil.Unknown,
		StatusMessage: err.Error(),
	}
}
