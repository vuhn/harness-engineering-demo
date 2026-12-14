package apperror

import (
	"fmt"
	"runtime"
	"strings"
)

// the most frames kept of where a cause was added
const maxFrames = 32

// moduleRoot is the folder of this service as the compiler recorded it, so that
// a trace keeps only its frames, by their path inside it.
var moduleRoot = func() string {
	_, file, _, _ := runtime.Caller(0)
	return strings.TrimSuffix(file, "internal/apperror/stack.go")
}()

// callers records the stack of whoever called the function that calls it.
func callers() []uintptr {
	pcs := make([]uintptr, maxFrames)
	// skip runtime.Callers, this function and the one that asked
	return pcs[:runtime.Callers(3, pcs)]
}

// Stack is where the cause was added, the closest call first, as
// "file:line function". Only frames of this service are listed. It is nil for an
// error without a cause.
//
// The cause itself carries no stack: the trace starts where it became an
// AppError, not inside the adapter that returned it.
func (e *AppError) Stack() []string {
	if len(e.stack) == 0 {
		return nil
	}
	var out []string
	frames := runtime.CallersFrames(e.stack)
	for {
		frame, more := frames.Next()
		if file, ours := strings.CutPrefix(frame.File, moduleRoot); ours {
			function := frame.Function[strings.LastIndex(frame.Function, "/")+1:]
			out = append(out, fmt.Sprintf("%s:%d %s", file, frame.Line, function))
		}
		if !more {
			return out
		}
	}
}

// Origin is the "file:line" where the cause was added, or "" without a cause.
func (e *AppError) Origin() string {
	stack := e.Stack()
	if len(stack) == 0 {
		return ""
	}
	origin, _, _ := strings.Cut(stack[0], " ")
	return origin
}
