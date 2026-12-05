package aoc2026_day5

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type TransformFn func(in string) string
type ButtonFactory func(exp string) (TransformFn, bool)

func noop(in string) string {
	return in
}

var factories = []ButtonFactory{
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[(\d+)\]`)
		matches := re.FindStringSubmatch(exp)
		if len(matches) == 0 {
			return noop, false
		}
		digit := matches[1]
		return func(in string) string {
			if in == "0" {
				return digit
			}
			return in + digit
		}, true
	},
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[\*(\d+)\]`)
		matches := re.FindStringSubmatch(exp)
		if len(matches) == 0 {
			return noop, false
		}
		mul, _ := strconv.Atoi(matches[1])
		return func(in string) string {
			inNum, _ := strconv.Atoi(in)
			return strconv.Itoa(inNum * mul)
		}, true
	},
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[\/(\d+)\]`)
		matches := re.FindStringSubmatch(exp)
		if len(matches) == 0 {
			return noop, false
		}
		mul, _ := strconv.Atoi(matches[1])
		return func(in string) string {
			inNum, _ := strconv.Atoi(in)
			return strconv.Itoa(inNum / mul)
		}, true
	},
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[(\d+)->(\d+)\]`)
		matches := re.FindStringSubmatch(exp)
		if len(matches) == 0 {
			return noop, false
		}
		from := matches[1]
		to := matches[2]
		return func(in string) string {
			return strings.ReplaceAll(in, from, to)
		}, true
	},
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[oct\]`)
		if !re.MatchString(exp) {
			return noop, false
		}
		return func(in string) string {
			num, _ := strconv.Atoi(in)
			return fmt.Sprintf("%o", num)
		}, true
	},
	func(exp string) (TransformFn, bool) {
		re := regexp.MustCompile(`\[bksp\]`)
		if !re.MatchString(exp) {
			return noop, false
		}
		return func(in string) string {
			out := in[:len(in)-1]
			if len(out) == 0 {
				return "0"
			}
			return out
		}, true
	},
}
