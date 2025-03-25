package localServiceUtil

import (
	"errors"

	"code.byted.org/overpass/ttop_local_platform/kitex_gen/ttop/local/platform"

	"code.byted.org/overpass/common/rpc_error"
)

func CheckRpcResponse(rsp interface{}, err error) error {
	if err == nil {
		return nil
	}
	var overpassErr *rpc_error.RPCError
	if errors.As(err, &overpassErr) {
		var errCode int32
		var errMsg string

		switch overpassErr.ErrType {
		case rpc_error.RPC_RESP_IS_NIL:
			errCode = RpcNoRsp
			errMsg = "rpc resp is nil, " + overpassErr.Error()
		case rpc_error.RPC_FAILED:
			errCode = RpcFail
			errMsg = "rpc fail, " + overpassErr.Error()
		case rpc_error.RPC_STATUS_CODE_NOT_ZERO:
			errCode = overpassErr.GetBizStatusCode()
			errMsg = overpassErr.GetBizStatusMessage()
		default:
			return err
		}

		return &CommonError{errCode: errCode, errMsg: errMsg}
	}
	return err
}

func CheckExternalResponse(rsp interface{}, extError *platform.ErrorStruct) error {
	if extError != nil {
		// 如果Code为nil或为空字符串或为"0"，且HttpStatusCode为nil或200，视为成功
		if (extError.Code == nil || *extError.Code == "" || *extError.Code == "0") &&
			(extError.HttpStatusCode == nil || *extError.HttpStatusCode == 200) {
			return nil
		}

		// 处理外部错误
		return HandleExternalError(extError)
	}

	// 无错误结构体，视为成功
	return nil
}

func HandleExternalError(extError *platform.ErrorStruct) error {
	// 将extError转换成CommonError
	var innerCode int32 = Unknown // 默认为Unknown错误

	// 处理字符串类型的错误码
	if extError.Code != nil && *extError.Code != "" && *extError.Code != "0" {
		// 将字符串错误码转换为int32
		innerCode = GetInnerCodeFromString(*extError.Code)
	}

	// 生成outErrCode
	outErrCode := ConvertInnerToOut(innerCode)

	return &CommonError{
		errCode:    innerCode,
		errMsg:     *extError.Message,
		outErrCode: outErrCode,
	}
}
