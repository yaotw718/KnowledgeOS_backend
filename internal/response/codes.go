package response

// 业务错误码。HTTP 状态码表达传输层结果，这里的 code 表达业务结果，
// 两个维度都需要正确，调用方各自判断。
const (
	CodeInvalidRequest     = 40000
	CodePasswordPadding    = 40010
	CodePasswordTooLong    = 40011
	CodeUnauthorized       = 40100
	CodeTokenExpired       = 40101
	CodeInvalidCredentials = 40102
	CodeForbidden          = 40300
	CodeNotFound           = 40400
	CodeEmailTaken         = 40900
	CodeInternal           = 50000
	CodeDegraded           = 50300
)
