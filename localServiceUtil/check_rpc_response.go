package localServiceUtil

import (
	"code.byted.org/overpass/common/rpc_error"
	"errors"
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
