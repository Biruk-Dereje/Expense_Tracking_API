package errors

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/joomcode/errorx"
)

var BadReq = fmt.Errorf("bad request")

type ErrorType struct {
	StatusCode int
	Type       *errorx.Type
}

var Error = []ErrorType{

	{
		StatusCode: http.StatusBadRequest,
		Type:       ErrInvalidUserInput,
	},

	{
		StatusCode: http.StatusBadRequest,
		Type:       ErrPoolNotStarted,
	},
	{
		StatusCode: http.StatusNotFound,
		Type:       ErrReportJobNotFound,
	},
	{
		StatusCode: http.StatusConflict,
		Type:       ErrReportJobAlreadyExists,
	},
	{
		StatusCode: http.StatusConflict,
		Type:       ErrInvalidReportJobState,
	},
}

var (
	invalidInput   = errorx.NewNamespace("validation error").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	poolNotStarted = errorx.NewNamespace("pool not started")
	poolIsStopping = errorx.NewNamespace("pool is stoping")
	reportJob      = errorx.NewNamespace("report job").
			ApplyModifiers(errorx.TypeModifierOmitStackTrace)
)

var (
	ErrInvalidUserInput            = errorx.NewType(invalidInput, "invalid user input")
	ErrPoolNotStarted              = errorx.NewType(poolNotStarted, "pool not started")
	ErrInvalidCategory             = errors.New("invalid category")
	ErrCategoryAlreadyExists       = errors.New("category already exists")
	ErrCategoryNotFound            = errors.New("category not found")
	ErrUserNotFound                = errors.New("user not found")
	ErrUserExists                  = errors.New("user already exists")
	ErrRefreshSessionNotFound      = errors.New("refresh session invalid")
	ErrCategoryExists              = errors.New("category already exists")
	ErrTransactionNotFound         = errors.New("transaction not found")
	ErrInvalidTransaction          = errors.New("invalid transaction")
	ErrInvalidTransactionFilter    = errors.New("invalid transaction filter")
	ErrInvalidTransactionList      = errors.New("invalid transaction list options")
	ErrInvalidTransactionDateRange = errors.New("invalid transaction date range")
	ErrInvalidInput                = errorx.NewType(invalidInput, "Task cannot be nil")
	ErrPoolStopped                 = errorx.NewType(poolIsStopping, "worker pool is stopping")
	ErrReportJobNotFound           = errorx.NewType(
		reportJob,
		"report job not found",
	)

	ErrReportJobAlreadyExists = errorx.NewType(
		reportJob,
		"report job already exists",
	)

	ErrInvalidReportJobState = errorx.NewType(
		reportJob,
		"invalid report job state",
	)
)
