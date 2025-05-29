package localServiceUtil

import (
	"fmt"
	"net/http"
	"strconv"

	"code.byted.org/gopkg/lang/conv"
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/base"
	"code.byted.org/overpass/ttop_local_platform/kitex_gen/ttop/local/platform"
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

// GetErrorType 根据错误代码的首位数字判断错误类型
// 0: 成功, 4开头: 业务报错, 5开头: 内部报错, 其他: 未知错误
func GetErrorType(errorCode int32) string {
	if errorCode == 0 {
		return "Success"
	}

	// 将错误代码转换为字符串以获取首位数字
	codeStr := fmt.Sprintf("%d", errorCode)
	if len(codeStr) == 0 {
		return "Unknown"
	}

	// 获取首位字符
	firstChar := codeStr[0]

	switch firstChar {
	case '4':
		return "BusinessError"
	case '5':
		return "InternalError"
	default:
		return "Unknown"
	}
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
	if httpCode == http.StatusInternalServerError || len(message) == 0 {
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

// GetInnerCodeFromString 将字符串类型的错误码转换为int32类型的内部错误码
func GetInnerCodeFromString(codeStr string) int32 {
	// 尝试将字符串转换为int32
	code, err := strconv.ParseInt(codeStr, 10, 32)
	if err != nil {
		return Unknown
	}

	// 返回转换后的错误码
	return int32(code)
}

// GetOutCodeFromString 将字符串类型的错误码转换为输出错误码
func GetOutCodeFromString(codeStr string) string {
	innerCode := GetInnerCodeFromString(codeStr)
	return ConvertInnerToOut(innerCode)
}

// GetHttpCodeFromString 将字符串类型的错误码转换为HTTP状态码
func GetHttpCodeFromString(codeStr string) int32 {
	innerCode := GetInnerCodeFromString(codeStr)
	return ConvertInnerToHttpCode(innerCode)
}
