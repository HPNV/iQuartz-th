package delivery

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"stockflow/backend/constant"
)

func pathID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		abortWithError(c, constant.BadRequest(constant.CodeValidation, "id must be a positive integer"))
		return 0, false
	}

	return id, true
}

func respondData(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func abortWithError(c *gin.Context, err error) {
	var appErr *constant.Error
	if errors.As(err, &appErr) {
		c.AbortWithStatusJSON(appErr.Status, gin.H{"error": errorPayload(appErr)})
		return
	}

	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": gin.H{
		"code":    constant.CodeInternal,
		"message": "internal server error",
	}})
}

func errorPayload(appErr *constant.Error) gin.H {
	payload := gin.H{"code": appErr.Code}
	if appErr.Message != "" {
		payload["message"] = appErr.Message
	}
	for key, value := range appErr.Fields {
		payload[key] = value
	}

	return payload
}

func bindJSON(c *gin.Context, dst any) error {
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return decodeError(err)
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return constant.BadRequest(constant.CodeValidation, "request body must contain exactly one JSON object")
	}

	return nil
}

func decodeError(err error) error {
	if errors.Is(err, io.EOF) {
		return constant.BadRequest(constant.CodeValidation, "request body is required")
	}

	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		field := typeErr.Field
		if field == "" {
			field = "body"
		}
		return constant.Validation(map[string]any{field: "must be a valid " + typeErr.Type.String()})
	}

	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return constant.BadRequest(constant.CodeValidation, "malformed JSON body")
	}

	if strings.HasPrefix(err.Error(), "json: unknown field ") {
		return constant.BadRequest(constant.CodeValidation,
			"unknown field "+strings.TrimPrefix(err.Error(), "json: unknown field "))
	}

	return constant.BadRequest(constant.CodeValidation, "invalid request body")
}
