package model

import "errors"

var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrAlreadyExists   = errors.New("already exists")
	ErrPRMerged        = errors.New("pull request merged")
	ErrNoAssigned      = errors.New(`no assignees`)
	ErrNoCandidate     = errors.New("no candidate")
)
