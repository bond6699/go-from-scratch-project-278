package handlers

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type RequestError struct {
	code int
	msg  gin.H
}

func newReqErr(code int, msg string) RequestError {
	return RequestError{code: code, msg: gin.H{"error": msg}}
}

func parseRangeParams(params string) (int32, int32, error) {
	params = strings.Replace(params, " ", "", len(params))
	params = strings.Trim(params, "[]")

	parts := strings.Split(params, ",")

	countParts := 2

	if len(parts) != countParts {
		return 0, 0, errors.New(
			"invalid count params, use only 2 non-negative integer value like as .../api/links?range=[2,4]",
		)
	}

	offset, err := strconv.ParseInt(parts[0], 10, 32)
	if err != nil {
		return 0, 0, errors.New("failed parse offset, use only non-negative integer value for offset")
	}

	limit, err := strconv.ParseInt(parts[1], 10, 32)
	if err != nil {
		return 0, 0, errors.New("failed parse limit, use only non-negative integer value for limit")
	}

	if offset < 0 || limit < 0 {
		return 0, 0, errors.New("invalid validate params, use only non-negative integer value")
	}

	return int32(offset), int32(limit), nil
}

func generateShortLinkName() (string, error) {
	digits := "0123456789"
	lower := "abcdefghijklmnopqrstuvwxyz"
	upper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alpha := lower + upper
	alphaNumeric := digits + alpha
	alphaNumericBytes := []byte(alphaNumeric)

	shortLinkNameLen := 6
	shortLinkNameBytes := []byte{}

	for i := 0; i <= shortLinkNameLen; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphaNumericBytes))))
		if err != nil {
			return "", err
		}

		shortLinkNameBytes = append(shortLinkNameBytes, alphaNumericBytes[n.Int64()])
	}

	return string(shortLinkNameBytes), nil
}

func isParseRequestBodyErr(err error) (bool, string) {
	if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
		for _, fieldErr := range validationErrors {
			switch fieldErr.Tag() {
			case "required":
				return true, "original_url is required"
			case "url":
				return true, "original_url must be a URL"
			}
		}
	}
	return false, ""
}
