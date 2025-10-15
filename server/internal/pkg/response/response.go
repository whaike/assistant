package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 错误码常量
const (
	// 成功
	CodeSuccess = 0

	// 系统错误 1xxx
	CodeSystemError     = 1001
	CodeInvalidParams   = 1002
	CodeInternalError   = 1003
	CodeDatabaseError   = 1004
	CodeFileUploadError = 1005
	CodeFileDeleteError = 1006

	// 认证授权错误 2xxx
	CodeUnauthorized      = 2001
	CodeTokenExpired      = 2002
	CodeTokenInvalid      = 2003
	CodePermissionDenied  = 2004
	CodeUserNotFound      = 2005
	CodePasswordIncorrect = 2006
	CodeUserExists        = 2007

	// 业务逻辑错误 3xxx
	CodeRecordNotFound   = 3001
	CodeRecordExists     = 3002
	CodeInvalidOperation = 3003
	CodeFamilyNotFound   = 3004
	CodeCategoryNotFound = 3005
	CodeBudgetNotFound   = 3006

	// AI服务错误 4xxx
	CodeAIServiceError    = 4001
	CodeAITimeout         = 4002
	CodeAIInvalidResponse = 4003

	// 数据库错误 5xxx
	CodeDBConnectionError = 5001
	CodeDBQueryError      = 5002
	CodeDBUpdateError     = 5003
	CodeDBDeleteError     = 5004
)

// 错误消息映射
var msgMap = map[int]string{
	CodeSuccess:           "操作成功",
	CodeSystemError:       "系统错误",
	CodeInvalidParams:     "参数错误",
	CodeInternalError:     "内部错误",
	CodeDatabaseError:     "数据库错误",
	CodeFileUploadError:   "文件上传失败",
	CodeFileDeleteError:   "文件删除失败",
	CodeUnauthorized:      "未授权",
	CodeTokenExpired:      "Token已过期",
	CodeTokenInvalid:      "Token无效",
	CodePermissionDenied:  "权限不足",
	CodeUserNotFound:      "用户不存在",
	CodePasswordIncorrect: "密码错误",
	CodeUserExists:        "用户已存在",
	CodeRecordNotFound:    "记录不存在",
	CodeRecordExists:      "记录已存在",
	CodeInvalidOperation:  "非法操作",
	CodeFamilyNotFound:    "家庭不存在",
	CodeCategoryNotFound:  "分类不存在",
	CodeBudgetNotFound:    "预算不存在",
	CodeAIServiceError:    "AI服务错误",
	CodeAITimeout:         "AI服务超时",
	CodeAIInvalidResponse: "AI响应无效",
	CodeDBConnectionError: "数据库连接错误",
	CodeDBQueryError:      "数据库查询错误",
	CodeDBUpdateError:     "数据库更新错误",
	CodeDBDeleteError:     "数据库删除错误",
}

// GetMsg 获取错误消息
func GetMsg(code int) string {
	msg, ok := msgMap[code]
	if ok {
		return msg
	}
	return msgMap[CodeSystemError]
}

// Success 成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: GetMsg(CodeSuccess),
		Data:    data,
	})
}

// SuccessWithMessage 成功响应（自定义消息）
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:    CodeSuccess,
		Message: message,
		Data:    data,
	})
}

// Error 错误响应
func Error(c *gin.Context, code int, message string) {
	if message == "" {
		message = GetMsg(code)
	}
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
	})
}

// ErrorWithData 错误响应（带数据）
func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	if message == "" {
		message = GetMsg(code)
	}
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: message,
		Data:    data,
	})
}
