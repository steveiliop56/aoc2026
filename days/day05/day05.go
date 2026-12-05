package day05

import (
	"strconv"
	"strings"
)

type Day05 struct{}

type Action int

const (
	ActionAppend Action = iota
	ActionMultiply
	ActionDivide
	ActionReplace
	ActionOctal
	ActionBackspace
)

type NumAction struct {
	action Action
	num    int
	// to is a special case for the replace action
	to int
}

func performAction(action NumAction, cur int) int {
	switch action.action {
	case ActionAppend:
		return (cur * 10) + action.num
	case ActionMultiply:
		return cur * action.num
	case ActionDivide:
		return cur / action.num
	case ActionReplace:
		cstr := strconv.Itoa(cur)
		fromstr := strconv.Itoa(action.num)
		tostr := strconv.Itoa(action.to)
		res := strings.ReplaceAll(cstr, fromstr, tostr)
		n, err := strconv.Atoi(res)
		if err != nil {
			panic(err)
		}
		return n
	case ActionOctal:
		res := strconv.FormatInt(int64(cur), 8)
		num, err := strconv.Atoi(res)
		if err != nil {
			panic(err)
		}
		return num
	case ActionBackspace:
		return cur / 10
	default:
		panic("unknown action")
	}
}

func lex(i string) NumAction {
	i = strings.TrimPrefix(i, "[")
	i = strings.TrimSuffix(i, "]")

	if i == "oct" {
		return NumAction{ActionOctal, 0, 0}
	}

	if i == "bksp" {
		return NumAction{ActionBackspace, 0, 0}
	}

	if strings.HasPrefix(i, "*") ||
		strings.HasPrefix(i, "/") {
		num, err := strconv.Atoi(i[1:])
		if err != nil {
			panic(err)
		}
		if strings.HasPrefix(i, "*") {
			return NumAction{ActionMultiply, num, 0}
		}
		return NumAction{ActionDivide, num, 0}
	}

	if strings.Contains(i, "->") {
		parts := strings.Split(i, "->")
		num, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		to, err := strconv.Atoi(parts[1])
		if err != nil {
			panic(err)
		}
		return NumAction{ActionReplace, num, to}
	}

	num, err := strconv.Atoi(i)

	if err != nil {
		panic(err)
	}

	return NumAction{ActionAppend, num, 0}
}
