package localServiceUtil

import (
	"testing"

	"code.byted.org/overpass/common/rpc_error"
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/ttop/local/platform"
)

func TestCheckRpcResponse(t *testing.T) {
	// 测试nil错误
	if err := CheckRpcResponse(nil, nil); err != nil {
		t.Errorf("Expected nil error for nil response, got %v", err)
	}

	// 测试RPC_RESP_IS_NIL错误
	rpcErr := &rpc_error.RPCError{
		ErrType: rpc_error.RPC_RESP_IS_NIL,
	}
	err := CheckRpcResponse(nil, rpcErr)
	if err == nil {
		t.Error("Expected non-nil error for RPC_RESP_IS_NIL")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetErrCode() != RpcNoRsp {
		t.Errorf("Expected ErrCode %d, got %d", RpcNoRsp, commonErr.GetErrCode())
	}

	// 测试RPC_FAILED错误
	rpcErr = &rpc_error.RPCError{
		ErrType: rpc_error.RPC_FAILED,
	}
	err = CheckRpcResponse(nil, rpcErr)
	if err == nil {
		t.Error("Expected non-nil error for RPC_FAILED")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetErrCode() != RpcFail {
		t.Errorf("Expected ErrCode %d, got %d", RpcFail, commonErr.GetErrCode())
	}

	// 测试RPC_STATUS_CODE_NOT_ZERO错误
	bizStatusCode := int32(1001)
	bizStatusMessage := "business error"
	rpcErr = &rpc_error.RPCError{
		ErrType:          rpc_error.RPC_STATUS_CODE_NOT_ZERO,
		BizStatusCode:    bizStatusCode,
		BizStatusMessage: bizStatusMessage,
	}
	err = CheckRpcResponse(nil, rpcErr)
	if err == nil {
		t.Error("Expected non-nil error for RPC_STATUS_CODE_NOT_ZERO")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetErrCode() != bizStatusCode {
		t.Errorf("Expected ErrCode %d, got %d", bizStatusCode, commonErr.GetErrCode())
	} else if commonErr.Error() != bizStatusMessage {
		t.Errorf("Expected ErrMsg %s, got %s", bizStatusMessage, commonErr.Error())
	}
}

func TestCheckExternalResponse(t *testing.T) {
	// 测试nil错误
	if err := CheckExternalResponse(nil); err != nil {
		t.Errorf("Expected nil error for nil response, got %v", err)
	}

	// 测试成功响应
	successResp := &platform.ErrorStruct{
		Code:           stringPtr("0"),
		Message:        stringPtr("success"),
		HttpStatusCode: int32Ptr(200),
	}
	if err := CheckExternalResponse(successResp); err != nil {
		t.Errorf("Expected nil error for success response, got %v", err)
	}

	// 测试错误响应
	errorResp := &platform.ErrorStruct{
		Code:           stringPtr("1001"),
		Message:        stringPtr("error"),
		HttpStatusCode: int32Ptr(400),
	}
	err := CheckExternalResponse(errorResp)
	if err == nil {
		t.Error("Expected non-nil error for error response")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetOutErrCode() != "1001" {
		t.Errorf("Expected OutErrCode 1001, got %s", commonErr.GetOutErrCode())
	}
}

func TestHandleExternalError(t *testing.T) {
	// 测试有效错误码
	errorResp := &platform.ErrorStruct{
		Code:           stringPtr("1001"),
		Message:        stringPtr("error"),
		HttpStatusCode: int32Ptr(400),
	}
	err := HandleExternalError(errorResp)
	if err == nil {
		t.Error("Expected non-nil error for error response")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetOutErrCode() != "1001" {
		t.Errorf("Expected OutErrCode 1001, got %s", commonErr.GetOutErrCode())
	}

	// 测试无效错误码
	invalidErrorResp := &platform.ErrorStruct{
		Code:           stringPtr("invalid"),
		Message:        stringPtr("error"),
		HttpStatusCode: int32Ptr(400),
	}
	err = HandleExternalError(invalidErrorResp)
	if err == nil {
		t.Error("Expected non-nil error for invalid error response")
	}
	if commonErr, ok := err.(*CommonError); !ok {
		t.Error("Expected CommonError type")
	} else if commonErr.GetErrCode() != Unknown {
		t.Errorf("Expected ErrCode %d, got %d", Unknown, commonErr.GetErrCode())
	}
}

// 辅助函数
func stringPtr(s string) *string {
	return &s
}

func int32Ptr(i int32) *int32 {
	return &i
}
