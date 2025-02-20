package localServiceUtil

import (
	"code.byted.org/gopkg/lang/conv"
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/base"
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/ttop/local/platform"
	"fmt"
	"net/http"
)

func NewOpError(errorCode string, errorMessage string, httpStatusCode int32) *platform.ErrorStruct {
	return &platform.ErrorStruct{
		Code:           conv.StringPtr(errorCode),
		Message:        conv.StringPtr(errorMessage),
		HttpStatusCode: conv.Int32Ptr(httpStatusCode),
	}
}

func NewOpInternalErrStruct() *platform.ErrorStruct {
	return &platform.ErrorStruct{

		Code:           conv.StringPtr(InternalError),
		Message:        conv.StringPtr(InternalError),
		HttpStatusCode: conv.Int32Ptr(int32(http.StatusInternalServerError)),
	}
}
func NewOpDefaultError() *platform.ErrorStruct {
	return &platform.ErrorStruct{
		Code:           conv.StringPtr(Ok),
		Message:        conv.StringPtr(Ok),
		HttpStatusCode: conv.Int32Ptr(int32(http.StatusOK)),
	}
}

func NewErrorDetails() *ErrorDetails {
	return &ErrorDetails{
		errorMap: make(map[string]CommonError),
	}
}

type ErrorCodeDetails struct {
	DownstreamCode int32
	InnerCode      int32
	OutCode        string
	HttpCode       int32
}

type ErrorCodes struct {
	DownstreamToInner map[int32]int32
	InnerToOut        map[int32]string
	OutToHttp         map[string]int32
}

func GetInnerCode(downstreamCode int32) int32 {
	if statusCode, exists := DownstreamToInner[downstreamCode]; exists {
		return statusCode
	}
	return Unknown
}

func GetOutCode(downstreamCode int32) string {
	statusCode := GetInnerCode(downstreamCode)
	if outCode, exists := InnerToOut[statusCode]; exists {
		return outCode
	}
	return InternalError
}

func GetHttpCode(downstreamCode int32) int32 {
	outCode := GetOutCode(downstreamCode)
	if httpCode, exists := OutToHttp[outCode]; exists {
		return httpCode
	}
	return http.StatusInternalServerError
}

func ConvertInnerToOut(innerCode int32) string {
	if outCode, exists := InnerToOut[innerCode]; exists {
		return outCode
	}
	return InternalError
}

func ConvertInnerToHttpCode(innerCode int32) int32 {
	outCode, exists := InnerToOut[innerCode]
	if !exists {
		return http.StatusInternalServerError
	}
	httpCode, exists := OutToHttp[outCode]
	if !exists {
		return http.StatusInternalServerError
	}
	return httpCode
}

func GetErrSource(innerCode int32) string {
	if innerCode == 0 {
		return "Success"
	}
	if _, exists := InnerToOut[innerCode]; !exists {
		return "Unknown"
	}
	codeStr := fmt.Sprintf("%d", innerCode)

	fourthChar := codeStr[3]

	switch fourthChar {
	case '1':
		return "OP"
	case '2':
		return "Merchant"
	case '3':
		return "Shop"
	case '4':
		return "Product"
	default:
		return "Unknown"
	}
}

func GetInnerErrName(code int32) string {
	if name, exists := innerToName[code]; exists {
		return name
	}
	return "Unknown"
}

func GetOutMsg(code string) string {
	if msg, exists := OutToMsg[code]; exists {
		return msg
	}
	return "Unknown"
}

func GenErrorStruct(outCode string, message string) *platform.ErrorStruct {
	outMsg := GenOutMsg(outCode, message)
	httpCode := OutToHttp[outCode]
	return &platform.ErrorStruct{
		Code:           conv.StringPtr(outCode),
		Message:        conv.StringPtr(outMsg),
		HttpStatusCode: conv.Int32Ptr(httpCode),
	}
}

func GenOutMsg(outCode string, message string) string {
	outMsg := message
	httpCode := OutToHttp[outCode]
	if httpCode == http.StatusInternalServerError || httpCode == http.StatusServiceUnavailable || len(message) == 0 {
		outMsg = GetOutMsg(outCode)
	}
	return outMsg
}

func GenBaseResp(innerCode int32, message string) *base.BaseResp {
	return &base.BaseResp{
		StatusCode:    innerCode,
		StatusMessage: message,
	}
}
