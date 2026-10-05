package utils

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"

	"elogika.vsb.cz/backend/modules/common"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator"
)

func GetRequestDataWithSearch[P any, R any](c *gin.Context, queryName string) (*common.ErrorResponse, *P, *R, *common.SearchRequest) {
	// Parse original data
	err, params, reqData := GetRequestData[P, R](c)
	if err != nil {
		return err, nil, nil, nil
	}

	var searchParams *common.SearchRequest
	searchParams, err = common.GetSearchParamsOrDefault(c, queryName)
	if err != nil {
		return err, nil, nil, nil
	}

	return nil, params, reqData, searchParams
}

func GetRequestData[P any, R any](c *gin.Context) (*common.ErrorResponse, *P, *R) {
	// Allocate params
	var params *P
	if reflect.TypeOf((*P)(nil)).Elem().Kind() != reflect.Interface {
		params = new(P) // allocate!
		if err := c.ShouldBindUri(params); err != nil {
			return &common.ErrorResponse{
				Code:    400,
				Message: "Invalid or missing URI parameters",
			}, nil, nil
		}
	}

	// Allocate request data
	var reqData *R
	if reflect.TypeOf((*R)(nil)).Elem().Kind() != reflect.Interface {
		reqData = new(R) // allocate!

		if err := c.ShouldBindJSON(reqData); err != nil {
			// A missing/empty body is reported as EOF by the JSON decoder.
			// Treat it as an empty JSON object and retry - the binding tags
			// (incl. `required`) are validated as usual.
			if isEmptyBody(err) {
				setBody(c, []byte("{}"))
				var retry R
				return toErrorResponse(c.ShouldBindJSON(&retry)), params, &retry
			}

			return toErrorResponse(err), nil, nil
		}
	}

	return nil, params, reqData
}

// toErrorResponse converts a binding error into an API error response
func toErrorResponse(err error) *common.ErrorResponse {
	if err == nil {
		return nil
	}

	if ve, ok := err.(validator.ValidationErrors); ok {
		return &common.ErrorResponse{
			Code:    422,
			Message: "Validation failed",
			Details: ve.Error(),
		}
	}

	return &common.ErrorResponse{
		Code:    422,
		Message: "Validation failed",
		Details: err.Error(),
	}
}

// isEmptyBody reports, whether the error was caused by a missing/empty request body
func isEmptyBody(err error) bool {
	if errors.Is(err, io.EOF) {
		return true
	}

	// Whitespace-only body is reported as a truncated JSON document
	return strings.Contains(err.Error(), "unexpected end of JSON input")
}

// setBody replaces the request body and keeps ContentLength in sync
func setBody(c *gin.Context, body []byte) {
	c.Request.Body = io.NopCloser(bytes.NewReader(body))
	c.Request.ContentLength = int64(len(body))
}
