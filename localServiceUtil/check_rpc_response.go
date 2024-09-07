package localServiceUtil

import (
	"code.byted.org/aweme_commerce/namek_err"
	"code.byted.org/overpass/common/rpc_error"
)

func CheckRpcResponse(rsp interface{}, err error) error {
	if err != nil {
		if overpassErr, ok := err.(*rpc_error.RPCError); ok {
			switch overpassErr.ErrType {
			case rpc_error.RPC_FAILED: // 原来: resp = nil , err != nil, overpass: resp = nil , err = RPCError{err}
				return overpassErr.OriginalErr //
			case rpc_error.RPC_RESP_IS_NIL: // 原来：resp = nil , err = nil, overpass: resp = nil , err =RPCError{}
				return &CommonError{errCode: RpcNoRsp, errMsg: "rpc resp is nil"}
			case rpc_error.RPC_STATUS_CODE_NOT_ZERO: // 原来: resp.StatusCode != 0 , err = nil, overpass: resp = nil, err = RPCError{StatusCode}
				if overpassErr != nil {
					statusCode, statusMsg := overpassErr.BizStatusCode, overpassErr.BizStatusMessage
					if namek_err.Validate(statusCode) {
						return &namek_err.NamekErr{
							Code: statusCode,
							Msg:  statusMsg,
						}
					}
					return &CommonError{errCode: statusCode, errMsg: statusMsg}
				}
				err = nil
			}
		}
	}
	return err
}
