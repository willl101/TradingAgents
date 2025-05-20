package localServiceUtil

import (
	"net/http"
	"testing"
)

func TestNewOpError(t *testing.T) {
	errorCode := "1001"
	errorMessage := "test error"
	httpStatusCode := int32(400)

	err := NewOpError(errorCode, errorMessage, httpStatusCode)
	if err == nil {
		t.Error("Expected non-nil error")
	}
	if *err.Code != errorCode {
		t.Errorf("Expected Code %s, got %s", errorCode, *err.Code)
	}
	if *err.Message != errorMessage {
		t.Errorf("Expected Message %s, got %s", errorMessage, *err.Message)
	}
	if *err.HttpStatusCode != httpStatusCode {
		t.Errorf("Expected HttpStatusCode %d, got %d", httpStatusCode, *err.HttpStatusCode)
	}
}

func TestNewOpInternalErrStruct(t *testing.T) {
	err := NewOpInternalErrStruct()
	if err == nil {
		t.Error("Expected non-nil error")
	}
	if *err.Code != InternalError {
		t.Errorf("Expected Code %s, got %s", InternalError, *err.Code)
	}
	if *err.Message != InternalError {
		t.Errorf("Expected Message %s, got %s", InternalError, *err.Message)
	}
	if *err.HttpStatusCode != int32(http.StatusInternalServerError) {
		t.Errorf("Expected HttpStatusCode %d, got %d", http.StatusInternalServerError, *err.HttpStatusCode)
	}
}

func TestNewOpDefaultError(t *testing.T) {
	err := NewOpDefaultError()
	if err == nil {
		t.Error("Expected non-nil error")
	}
	if *err.Code != Ok {
		t.Errorf("Expected Code %s, got %s", Ok, *err.Code)
	}
	if *err.Message != Ok {
		t.Errorf("Expected Message %s, got %s", Ok, *err.Message)
	}
	if *err.HttpStatusCode != int32(http.StatusOK) {
		t.Errorf("Expected HttpStatusCode %d, got %d", http.StatusOK, *err.HttpStatusCode)
	}
}

func TestGetInnerCode(t *testing.T) {
	// 测试已知的下游错误码
	downstreamCode := int32(1000001) // MerchantInvalidParams
	innerCode := GetInnerCode(downstreamCode)
	if innerCode != MerchantInvalidParams {
		t.Errorf("Expected inner code %d for downstream code %d, got %d", MerchantInvalidParams, downstreamCode, innerCode)
	}

	// 测试未知的下游错误码
	unknownDownstreamCode := int32(9999)
	innerCode = GetInnerCode(unknownDownstreamCode)
	if innerCode != Unknown {
		t.Errorf("Expected Unknown inner code for unknown downstream code %d, got %d", unknownDownstreamCode, innerCode)
	}
}

func TestGetOutCode(t *testing.T) {
	// 测试已知的下游错误码
	downstreamCode := int32(1000001) // MerchantInvalidParams -> InvalidParams
	outCode := GetOutCode(downstreamCode)
	if outCode != InvalidParams {
		t.Errorf("Expected out code %s for downstream code %d, got %s", InvalidParams, downstreamCode, outCode)
	}

	// 测试未知的下游错误码
	unknownDownstreamCode := int32(9999)
	outCode = GetOutCode(unknownDownstreamCode)
	if outCode != InternalError {
		t.Errorf("Expected InternalError out code for unknown downstream code %d, got %s", unknownDownstreamCode, outCode)
	}
}

func TestGetHttpCode(t *testing.T) {
	// 测试已知的下游错误码
	downstreamCode := int32(1000001) // MerchantInvalidParams -> 400
	httpCode := GetHttpCode(downstreamCode)
	if httpCode != http.StatusBadRequest {
		t.Errorf("Expected HTTP code %d for downstream code %d, got %d", http.StatusBadRequest, downstreamCode, httpCode)
	}

	// 测试未知的下游错误码
	unknownDownstreamCode := int32(9999)
	httpCode = GetHttpCode(unknownDownstreamCode)
	if httpCode != http.StatusInternalServerError {
		t.Errorf("Expected 500 HTTP code for unknown downstream code %d, got %d", unknownDownstreamCode, httpCode)
	}
}

func TestConvertInnerToOut(t *testing.T) {
	// 测试已知的内部错误码
	innerCode := int32(OpInvalidParams)
	outCode := ConvertInnerToOut(innerCode)
	if outCode != InvalidParams {
		t.Errorf("Expected out code %s for inner code %d, got %s", InvalidParams, innerCode, outCode)
	}

	// 测试未知的内部错误码
	unknownInnerCode := int32(9999)
	outCode = ConvertInnerToOut(unknownInnerCode)
	if outCode != InternalError {
		t.Errorf("Expected InternalError out code for unknown inner code %d, got %s", unknownInnerCode, outCode)
	}
}

func TestConvertInnerToHttpCode(t *testing.T) {
	// 测试已知的内部错误码
	innerCode := int32(OpInvalidParams)
	httpCode := ConvertInnerToHttpCode(innerCode)
	if httpCode != http.StatusBadRequest {
		t.Errorf("Expected HTTP code %d for inner code %d, got %d", http.StatusBadRequest, innerCode, httpCode)
	}

	// 测试未知的内部错误码
	unknownInnerCode := int32(9999)
	httpCode = ConvertInnerToHttpCode(unknownInnerCode)
	if httpCode != http.StatusInternalServerError {
		t.Errorf("Expected 500 HTTP code for unknown inner code %d, got %d", unknownInnerCode, httpCode)
	}
}

func TestGetErrSource(t *testing.T) {
	testCases := []struct {
		innerCode int32
		expected  string
	}{
		{0, "Success"},
		{OpInvalidParams, "OP"},
		{MerchantInvalidParams, "Merchant"},
		{ShopInvalidParams, "Shop"},
		{ProductInvalidParams, "Product"},
		{OpInternalError, "OP"},
		{9999, "Unknown"},
	}

	for _, tc := range testCases {
		source := GetErrSource(tc.innerCode)
		if source != tc.expected {
			t.Errorf("Expected source %s for inner code %d, got %s", tc.expected, tc.innerCode, source)
		}
	}
}

func TestGetInnerErrName(t *testing.T) {
	// 测试已知的内部错误码
	innerCode := int32(OpInvalidParams)
	name := GetInnerErrName(innerCode)
	if name != "OpInvalidParams" {
		t.Errorf("Expected name %s for inner code %d, got %s", "OpInvalidParams", innerCode, name)
	}

	// 测试未知的内部错误码
	unknownInnerCode := int32(9999)
	name = GetInnerErrName(unknownInnerCode)
	if name != "Unknown" {
		t.Errorf("Expected Unknown name for unknown inner code %d, got %s", unknownInnerCode, name)
	}
}

func TestGetOutMsg(t *testing.T) {
	// 测试已知的外部错误码
	outCode := InvalidParams
	msg := GetOutMsg(outCode)
	if msg != "Invalid parameters provided" {
		t.Errorf("Expected message %s for out code %s, got %s", "Invalid parameters provided", outCode, msg)
	}

	// 测试未知的外部错误码
	unknownOutCode := "9999"
	msg = GetOutMsg(unknownOutCode)
	if msg != "Unknown" {
		t.Errorf("Expected Unknown message for unknown out code %s, got %s", unknownOutCode, msg)
	}
}

func TestGenErrorStruct(t *testing.T) {
	outCode := InvalidParams
	message := "test error"
	err := GenErrorStruct(outCode, message)
	if err == nil {
		t.Error("Expected non-nil error")
	}
	if *err.Code != outCode {
		t.Errorf("Expected Code %s, got %s", outCode, *err.Code)
	}
	if *err.Message != message {
		t.Errorf("Expected Message %s, got %s", message, *err.Message)
	}
}

func TestGenOutMsg(t *testing.T) {
	// 测试正常消息
	outCode := InvalidParams
	message := "test error"
	msg := GenOutMsg(outCode, message)
	if msg != message {
		t.Errorf("Expected message %s, got %s", message, msg)
	}

	// 测试空消息
	msg = GenOutMsg(outCode, "")
	if msg == "" {
		t.Error("Expected non-empty message for empty input")
	}
}

func TestGenBaseResp(t *testing.T) {
	innerCode := int32(OpInvalidParams)
	message := "test error"
	resp := GenBaseResp(innerCode, message)
	if resp == nil {
		t.Error("Expected non-nil response")
	}
	if resp.StatusCode != innerCode {
		t.Errorf("Expected StatusCode %d, got %d", innerCode, resp.StatusCode)
	}
	if resp.StatusMessage != message {
		t.Errorf("Expected StatusMessage %s, got %s", message, resp.StatusMessage)
	}
}

func TestGetInnerCodeFromString(t *testing.T) {
	// 测试有效的错误码字符串
	codeStr := "4001001" // OpInvalidParams
	code := GetInnerCodeFromString(codeStr)
	if code != OpInvalidParams {
		t.Errorf("Expected code %d for string %s, got %d", OpInvalidParams, codeStr, code)
	}

	// 测试无效的错误码字符串
	invalidCodeStr := "invalid"
	code = GetInnerCodeFromString(invalidCodeStr)
	if code != Unknown {
		t.Errorf("Expected Unknown code for invalid string %s, got %d", invalidCodeStr, code)
	}
}

func TestGetOutCodeFromString(t *testing.T) {
	// 测试有效的错误码字符串
	codeStr := "4001001" // OpInvalidParams -> InvalidParams
	outCode := GetOutCodeFromString(codeStr)
	if outCode != InvalidParams {
		t.Errorf("Expected out code %s for string %s, got %s", InvalidParams, codeStr, outCode)
	}

	// 测试无效的错误码字符串
	invalidCodeStr := "invalid"
	outCode = GetOutCodeFromString(invalidCodeStr)
	if outCode != InternalError {
		t.Errorf("Expected InternalError out code for invalid string %s, got %s", invalidCodeStr, outCode)
	}
}

func TestGetHttpCodeFromString(t *testing.T) {
	// 测试有效的错误码字符串
	codeStr := "4001001" // OpInvalidParams -> 400
	httpCode := GetHttpCodeFromString(codeStr)
	if httpCode != http.StatusBadRequest {
		t.Errorf("Expected HTTP code %d for string %s, got %d", http.StatusBadRequest, codeStr, httpCode)
	}

	// 测试无效的错误码字符串
	invalidCodeStr := "invalid"
	httpCode = GetHttpCodeFromString(invalidCodeStr)
	if httpCode != http.StatusInternalServerError {
		t.Errorf("Expected 500 HTTP code for invalid string %s, got %d", invalidCodeStr, httpCode)
	}
}
