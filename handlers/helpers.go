package handlers

import (
	"errors"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type RequestError struct {
	code int
	msg  gin.H
}

func newReqErr(code int, msg string) RequestError {
	return RequestError{code: code, msg: gin.H{"error": msg}}
}

func parseRangeParams(params string) (int32, int32, error) {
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

func generateShortLinkName() string {
	digits := "0123456789"
	lower := "abcdefghijklmnopqrstuvwxyz"
	upper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	alpha := lower + upper
	alphaNumeric := digits + alpha
	alphaNumericBytes := []byte(alphaNumeric)

	rand.Shuffle(len(alphaNumericBytes), func(i, j int) {
		alphaNumericBytes[i], alphaNumericBytes[j] = alphaNumericBytes[j], alphaNumericBytes[i]
	})

	return string(alphaNumericBytes[:6])
}
