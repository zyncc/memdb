package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Value struct {
	typ   byte
	str   string
	num   int
	array []Value
}

type RESPReader struct {
	r *bufio.Reader
}

func NewRESPReader(r io.Reader) *RESPReader {
	return &RESPReader{
		r: bufio.NewReader(r),
	}
}

func (rr *RESPReader) Read() (Value, error) {
	b, err := rr.r.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch b {
	case '+':
		return rr.readSimpleString()
	case '-':
		return rr.readError()
	case ':':
		return rr.readInteger()
	case '$':
		return rr.readBulkString()
	case '*':
		return rr.readArray()
	default:
		return Value{}, fmt.Errorf("unknown type byte: %q", b)
	}
}

func (rr *RESPReader) readLine() (string, error) {
	line, err := rr.r.ReadString('\n')
	if err != nil {
		return "", err
	}

	return strings.TrimRight(line, "\r\n"), nil
}

func (rr *RESPReader) readSimpleString() (Value, error) {
	s, err := rr.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{typ: '+', str: s}, nil
}

func (rr *RESPReader) readError() (Value, error) {
	s, err := rr.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{typ: '-', str: s}, nil
}

func (rr *RESPReader) readInteger() (Value, error) {
	s, err := rr.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return Value{}, err
	}
	return Value{typ: ':', num: n}, nil
}

func (rr *RESPReader) readBulkString() (Value, error) {
	s, err := rr.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return Value{}, err
	}

	if n == -1 {
		return Value{typ: '$', str: ""}, nil // null bulk string
	}
	buf := make([]byte, n+2)
	_, err = io.ReadFull(rr.r, buf)
	if err != nil {
		return Value{}, err
	}
	return Value{typ: '$', str: string(buf[:n])}, nil
}

func (rr *RESPReader) readArray() (Value, error) {
	s, err := rr.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return Value{}, err
	}

	arr := make([]Value, n)
	for i := range arr {
		arr[i], err = rr.Read()
		if err != nil {
			return Value{}, err
		}
	}
	return Value{typ: '*', array: arr}, nil
}

// --- Writer ---

type RESPWriter struct {
	w io.Writer
}

func NewRESPWriter(w io.Writer) *RESPWriter {
	return &RESPWriter{w: w}
}

func (rw *RESPWriter) WriteSimpleString(s string) {
	fmt.Fprintf(rw.w, "+%s\r\n", s)
}

func (rw *RESPWriter) WriteError(s string) {
	fmt.Fprintf(rw.w, "-ERR %s\r\n", s)
}

func (rw *RESPWriter) WriteInteger(n int) {
	fmt.Fprintf(rw.w, ":%d\r\n", n)
}

func (rw *RESPWriter) WriteBulkString(s string) {
	fmt.Fprintf(rw.w, "$%d\r\n%s\r\n", len(s), s)
}

func (rw *RESPWriter) WriteNull() {
	fmt.Fprintf(rw.w, "$-1\r\n")
}
