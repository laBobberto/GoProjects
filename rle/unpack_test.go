package main

import (
	"testing"
)

func TestUnpack(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"Basic unpacking", "a4bc2d5e", "aaaabccddddde", false},
		{"No digits", "abcd", "abcd", false},
		{"Empty string", "", "", false},
		{"Error start with digit", "45", "", true},
		{"Error consecutive digits", "a45", "", true}, // a повторится 4 раза, 5 вызовет ошибку
		{"Escape digit", `qwe\4\5`, "qwe45", false},
		{"Escape with repetition", `qwe\45`, "qwe44444", false},
		{"Escape backslash", `\\`, `\`, false},
		{"Error trailing slash", `abc\`, "", true},
		{"Zero repetition", "a0", "", false}, // Корректно удаляет символ
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Unpack(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Unpack() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("Unpack() = %q, want %q", got, tt.want)
			}
		})
	}
}
