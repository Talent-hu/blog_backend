package bizerr

import "blog_backend/pkg/model"

const (
	SuccessCode  = 200
	ParamErrCode = 400
)

type Result model.Result

func (r Result) Error() string {
	return r.Message
}

func NewArgsErr(msg string) *Result {
	return &Result{
		Code:    ParamErrCode,
		Message: msg,
		Data:    nil,
	}
}
