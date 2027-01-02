package main

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func TestReadCommandValid(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			name: "single arg PING",
			in:   "*1\r\n$4\r\nPING\r\n",
			want: []string{"PING"},
		},
		{
			name: "multi arg SET",
			in:   "*3\r\n$3\r\nSET\r\n$3\r\nkey\r\n$5\r\nvalue\r\n",
			want: []string{"SET", "key", "value"},
		},
		{
			name: "empty bulk string",
			in:   "*2\r\n$4\r\nECHO\r\n$0\r\n\r\n",
			want: []string{"ECHO", ""},
		},
		{
			name: "bulk string containing CRLF",
			in:   "*2\r\n$4\r\nECHO\r\n$6\r\na\r\nb\nc\r\n",
			want: []string{"ECHO", "a\r\nb\nc"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := bufio.NewReader(strings.NewReader(tc.in))
			got, err := readCommand(r)
			if err != nil {
				t.Fatalf("readCommand returned error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReadCommandErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{name: "empty input", in: ""},
		{name: "eof after array header", in: "*1\r\n"},
		{name: "missing star", in: "PING\r\n"},
		{name: "zero array length", in: "*0\r\n"},
		{name: "negative array length", in: "*-1\r\n"},
		{name: "array length over limit", in: "*1025\r\n"},
		{name: "non-int array length", in: "*abc\r\n"},
		{name: "missing dollar", in: "*1\r\n+PING\r\n"},
		{name: "negative bulk length", in: "*1\r\n$-1\r\n"},
		{name: "bulk length over limit", in: "*1\r\n$1048577\r\n"},
		{name: "non-int bulk length", in: "*1\r\n$abc\r\n"},
		{name: "truncated bulk payload", in: "*1\r\n$4\r\nPI"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := bufio.NewReader(strings.NewReader(tc.in))
			if _, err := readCommand(r); err == nil {
				t.Fatalf("expected error for %q, got nil", tc.in)
			}
		})
	}
}
