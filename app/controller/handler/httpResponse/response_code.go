package httpresponse

import (
	"context"
	"forex-edu/app/model/response"
	"forex-edu/log"
	"forex-edu/util"
	"net/http"
	"strings"
)

// service code
const (
	ServiceCodeMandiri  = "25"
	ServiceErrorDefault = "The system is currently experiencing issues. Please try again later"
)

// general codes
const (
	SuccessResp                   = "00"
	ErrCodeJsonDecode             = "01"
	ErrCodeInvalidRequest         = "02"
	ErrCodeInvalidService         = "03"
	ErrCodeInvalidExternalRequest = "04"
	ErrCodeInvalidAuth            = "05"
)

func GetErrorMessage(err string) string {
	errorMessage := strings.Split(err, ":")
	return strings.TrimSpace(errorMessage[len(errorMessage)-1])
}

func ErrorHandler(ctx context.Context, err error, status int, internalMessage string, resp *response.GeneralResponse) {
	if internalMessage != "" {
		resp.SetError(internalMessage)
	} else {
		resp.SetError(GetErrorMessage(err.Error()))
	}

	if status >= http.StatusInternalServerError {
		if internalMessage != "" {
			resp.SetError(internalMessage)
		}
		log.Logging.Error.Errorln(util.RequestIDLog(ctx) + err.Error())
		return
	}

	log.Logging.Access.Warnln(util.RequestIDLog(ctx) + err.Error())
}

func ErrorExternalHandler(ctx context.Context, err error, status int) {
	if status >= http.StatusInternalServerError {
		log.Logging.Error.Errorln(util.RequestIDLog(ctx) + err.Error())
		return
	}
	log.Logging.Access.Warnln(util.RequestIDLog(ctx) + err.Error())
}
