package localServiceUtil

import "net/http"

// inner error codes
const (
	Success                       = 0
	OpPartialFailure              = 4001009
	Unknown                       = 5000000
	OpInvalidParams               = 4001001
	MerchantNameEmpty             = 4001002
	ShopNameEmpty                 = 4001003
	ProductNameEmpty              = 4001004
	MerchantIdEmpty               = 4001005
	ShopIdEmpty                   = 4001006
	ProductIdEmpty                = 4001007
	VersionNotNewerThanCurrent    = 4001008
	MerchantInvalidParams         = 4002001
	ShopInvalidParams             = 4003001
	ShopInvalidOperableCountries  = 4003002
	ProductInvalidParams          = 4004001
	MerchantIdNotExist            = 4002002
	ShopIdNotExist                = 4003002
	ProductUploadImageError       = 4004002
	ProductShopInvalid            = 4004003
	MerchantNameExist             = 4002003
	ShopNameExist                 = 4003003
	CategoryNotExist              = 4003004
	ProductSellingPriceGeOriginal = 4004004
	MerchantPermissionError       = 4032001
	ShopPermissionError           = 4033001
	ProductPermissionError        = 4034001
	OpInternalError               = 5001001
	OpRawDataError                = 5001002
	RpcNoBaseRsp                  = 5001003
	RpcNoRsp                      = 5001004
	RpcFail                       = 5001005
	MerchantInternalError         = 5002001
	ShopInternalError             = 5003001
	CategoryConfError             = 5003002
	ProductInternalError          = 5004001

	// External pull error codes
	ExtPullInvalidParams  = 4006001
	ExtPullBusinessError  = 4006002
	ExtPullEmptyDataError = 4006003
	ExtPullAuthError      = 4016001
	ExtPullForbidden      = 4036001
	ExtPullNotFound       = 4046001
	ExtPullRateLimit      = 4296001
	ExtPullServerError    = 5006001
	ExtPullDataParseError = 5026001
	ExtPullUnavailable    = 5036001
	ExtPullTimeout        = 5046001
)

var innerToName = map[int32]string{
	Success:                       "Success",
	OpInvalidParams:               "OpInvalidParams",
	MerchantNameEmpty:             "MerchantNameEmpty",
	ShopNameEmpty:                 "ShopNameEmpty",
	ProductNameEmpty:              "ProductNameEmpty",
	MerchantIdEmpty:               "MerchantIdEmpty",
	ShopIdEmpty:                   "ShopIdEmpty",
	ProductIdEmpty:                "ProductIdEmpty",
	MerchantInvalidParams:         "MerchantInvalidParams",
	ShopInvalidParams:             "ShopInvalidParams",
	ProductInvalidParams:          "ProductInvalidParams",
	MerchantIdNotExist:            "MerchantIdNotExist",
	ShopIdNotExist:                "ShopIdNotExist",
	ProductUploadImageError:       "ProductUploadImageError",
	ProductShopInvalid:            "ProductShopInvalid",
	MerchantNameExist:             "MerchantNameExist",
	ShopNameExist:                 "ShopNameExist",
	ProductSellingPriceGeOriginal: "ProductSellingPriceGeOriginal",
	MerchantPermissionError:       "MerchantPermissionError",
	ShopPermissionError:           "ShopPermissionError",
	ProductPermissionError:        "ProductPermissionError",
	Unknown:                       "Unknown",
	OpInternalError:               "OpInternalError",
	OpRawDataError:                "OpRawDataError",
	RpcNoRsp:                      "RpcNoRsp",
	RpcNoBaseRsp:                  "RpcNoBaseRsp",
	RpcFail:                       "RpcFail",
	MerchantInternalError:         "MerchantInternalError",
	ShopInternalError:             "ShopInternalError",
	ProductInternalError:          "ProductInternalError",
	VersionNotNewerThanCurrent:    "VersionNotNewerThanCurrent",
	OpPartialFailure:              "OpPartialFailure",

	// External pull error names
	ExtPullInvalidParams:  "ExtPullInvalidParams",
	ExtPullBusinessError:  "ExtPullBusinessError",
	ExtPullEmptyDataError: "ExtPullEmptyDataError",
	ExtPullAuthError:      "ExtPullAuthError",
	ExtPullForbidden:      "ExtPullForbidden",
	ExtPullNotFound:       "ExtPullNotFound",
	ExtPullRateLimit:      "ExtPullRateLimit",
	ExtPullServerError:    "ExtPullServerError",
	ExtPullDataParseError: "ExtPullDataParseError",
	ExtPullUnavailable:    "ExtPullUnavailable",
	ExtPullTimeout:        "ExtPullTimeout",
}

var DownstreamToInner = map[int32]int32{
	1000001:  MerchantInvalidParams,
	2000001:  ShopInvalidParams,
	2002001:  ShopInvalidParams,
	2001007:  ShopInvalidParams,
	2001001:  ShopInvalidParams,
	2001002:  ShopInvalidParams,
	2001003:  ShopInvalidParams,
	2002003:  ShopInvalidOperableCountries,
	-8000233: Success,
	-9990000: ProductInvalidParams,
	4000002:  ProductInvalidParams,
	-9990001: ProductInvalidParams,
	4000001:  ProductInvalidParams,
	-9990100: ProductInvalidParams,
	-9990202: ProductInvalidParams,
	-8000201: ProductInvalidParams,
	-8000238: ProductInvalidParams,
	-8000240: ProductInvalidParams,
	-8000244: ProductInvalidParams,
	-8000245: ProductInvalidParams,
	-8000241: ProductInvalidParams,
	-8000212: ProductInvalidParams,
	1001004:  MerchantNameExist,
	2001005:  ShopNameExist,
	-8000001: ProductIdEmpty,
	-8000228: ProductSellingPriceGeOriginal,
	-8000101: ProductUploadImageError,
	-8000223: ProductShopInvalid,
	1000002:  MerchantPermissionError,
	2000002:  ShopPermissionError,
	-9995801: ProductPermissionError,
	-8000232: ProductPermissionError,
	4000007:  ProductPermissionError,
	-8000224: ProductPermissionError,
	4000004:  ProductPermissionError,
	1001001:  MerchantInvalidParams,
	1001006:  MerchantInternalError,
	1009999:  MerchantInternalError,
	2009999:  ShopInternalError,
	1002006:  CategoryConfError,
	-99999:   ProductInternalError,
	4009999:  ProductInternalError,
	-8000247: ExtPullEmptyDataError,
	-8000248: ExtPullEmptyDataError,
	-8000309: ExtPullEmptyDataError,
	-8000310: ExtPullEmptyDataError,
	-8000311: ExtPullEmptyDataError,
}

// out error codes
const (
	Ok                         = "ok"
	PartialFailure             = "partial_failure"
	InvalidParams              = "invalid_params"
	MerchantIdError            = "merchant_id_error"
	ProductIdError             = "product_id_error"
	ShopIdError                = "shop_id_error"
	MerchantNameError          = "merchant_name_error"
	ShopNameError              = "shop_name_error"
	ProductNameError           = "product_name_error"
	ProductSellingPriceInvalid = "product_selling_price_invalid"
	ProductImageUrlInvalid     = "product_image_url_invalid"
	ShopErrorOrCreating        = "shop_error_or_creating"
	PermissionError            = "permission_error"
	VersionError               = "version_error"
	InternalError              = "internal_error"
	// External pull error output codes
	ExtPullInvalidParamsOut  = "ext_pull_invalid_params"
	ExtPullBusinessErrorOut  = "ext_pull_business_error"
	ExtPullAuthErrorOut      = "ext_pull_auth_error"
	ExtPullForbiddenOut      = "ext_pull_forbidden"
	ExtPullNotFoundOut       = "ext_pull_not_found"
	ExtPullRateLimitOut      = "ext_pull_rate_limit"
	ExtPullServerErrorOut    = "ext_pull_server_error"
	ExtPullDataParseErrorOut = "ext_pull_data_parse_error"
	ExtPullUnavailableOut    = "ext_pull_unavailable"
	ExtPullTimeoutOut        = "ext_pull_timeout"
)

var OutToMsg = map[string]string{
	Ok:                         "Everything is OK",
	InvalidParams:              "Invalid parameters provided",
	InternalError:              "Internal server error",
	MerchantIdError:            "merchant_id is missing or invalid",
	ProductIdError:             "product_id is missing or invalid",
	ShopIdError:                "shop_id is missing or invalid",
	MerchantNameError:          "merchant_name is missing or invalid",
	ShopNameError:              "shop_name is missing or invalid",
	ProductNameError:           "product_name is missing or invalid",
	ProductSellingPriceInvalid: "Product selling price is higher than original price",
	ProductImageUrlInvalid:     "Product image url is invalid",
	ShopErrorOrCreating:        "Shop is not valid",
	PermissionError:            "Permission denied",
	VersionError:               "Version not newer than current",

	// External pull error messages
	ExtPullInvalidParamsOut:  "Missing required field or invalid parameters",
	ExtPullBusinessErrorOut:  "Price/availability changed during booking",
	ExtPullAuthErrorOut:      "Invalid API credentials",
	ExtPullForbiddenOut:      "API access forbidden",
	ExtPullNotFoundOut:       "Hotel data not found",
	ExtPullRateLimitOut:      "Exceeded API call quota",
	ExtPullServerErrorOut:    "Internal server error",
	ExtPullDataParseErrorOut: "Invalid data structure",
	ExtPullUnavailableOut:    "Service temporarily unavailable",
	ExtPullTimeoutOut:        "No response within timeout period",
}

var InnerToOut = map[int32]string{
	Success:                       Ok,
	OpPartialFailure:              PartialFailure,
	OpInvalidParams:               InvalidParams,
	MerchantInvalidParams:         InvalidParams,
	ShopInvalidParams:             InvalidParams,
	ProductInvalidParams:          InvalidParams,
	CategoryNotExist:              InvalidParams,
	Unknown:                       InternalError,
	MerchantNameEmpty:             MerchantNameError,
	MerchantNameExist:             MerchantNameError,
	ShopNameEmpty:                 ShopNameError,
	ShopNameExist:                 ShopNameError,
	ProductNameEmpty:              ProductNameError,
	MerchantIdEmpty:               MerchantIdError,
	MerchantIdNotExist:            MerchantIdError,
	ShopIdEmpty:                   ShopIdError,
	ShopIdNotExist:                ShopIdError,
	ProductIdEmpty:                ProductIdError,
	ProductUploadImageError:       ProductImageUrlInvalid,
	ProductShopInvalid:            ShopErrorOrCreating,
	ProductSellingPriceGeOriginal: ProductSellingPriceInvalid,
	VersionNotNewerThanCurrent:    VersionError,
	MerchantPermissionError:       PermissionError,
	ShopPermissionError:           PermissionError,
	ProductPermissionError:        PermissionError,
	OpInternalError:               InternalError,
	OpRawDataError:                InternalError,
	RpcNoRsp:                      InternalError,
	RpcNoBaseRsp:                  InternalError,
	RpcFail:                       InternalError,
	MerchantInternalError:         InternalError,
	ShopInternalError:             InternalError,
	CategoryConfError:             InternalError,
	ProductInternalError:          InternalError,

	// External pull error mappings
	ExtPullInvalidParams:  ExtPullInvalidParamsOut,
	ExtPullBusinessError:  ExtPullBusinessErrorOut,
	ExtPullEmptyDataError: ExtPullBusinessErrorOut,
	ExtPullAuthError:      ExtPullAuthErrorOut,
	ExtPullForbidden:      ExtPullForbiddenOut,
	ExtPullNotFound:       ExtPullNotFoundOut,
	ExtPullRateLimit:      ExtPullRateLimitOut,
	ExtPullServerError:    ExtPullServerErrorOut,
	ExtPullDataParseError: ExtPullDataParseErrorOut,
	ExtPullUnavailable:    ExtPullUnavailableOut,
	ExtPullTimeout:        ExtPullTimeoutOut,
}

var OutToHttp = map[string]int32{
	Ok:                         http.StatusOK,
	PartialFailure:             http.StatusBadRequest,
	InvalidParams:              http.StatusBadRequest,
	MerchantIdError:            http.StatusBadRequest,
	ShopIdError:                http.StatusBadRequest,
	ProductIdError:             http.StatusBadRequest,
	MerchantNameError:          http.StatusBadRequest,
	ShopNameError:              http.StatusBadRequest,
	ProductNameError:           http.StatusBadRequest,
	ProductSellingPriceInvalid: http.StatusBadRequest,
	ProductImageUrlInvalid:     http.StatusBadRequest,
	ShopErrorOrCreating:        http.StatusBadRequest,
	VersionError:               http.StatusBadRequest,
	PermissionError:            http.StatusForbidden,
	InternalError:              http.StatusInternalServerError,

	// External pull HTTP status mappings
	ExtPullInvalidParamsOut:  http.StatusBadRequest,          // 400
	ExtPullBusinessErrorOut:  http.StatusBadRequest,          // 400
	ExtPullAuthErrorOut:      http.StatusUnauthorized,        // 401
	ExtPullForbiddenOut:      http.StatusForbidden,           // 403
	ExtPullNotFoundOut:       http.StatusNotFound,            // 404
	ExtPullRateLimitOut:      http.StatusTooManyRequests,     // 429
	ExtPullServerErrorOut:    http.StatusInternalServerError, // 500
	ExtPullDataParseErrorOut: http.StatusBadGateway,          // 502
	ExtPullUnavailableOut:    http.StatusInternalServerError, // 503
	ExtPullTimeoutOut:        http.StatusGatewayTimeout,      // 504
}
