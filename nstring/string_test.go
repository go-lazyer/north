package nstring

import (
	"testing"
)

func TestToUpperCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello_world", "HelloWorld"},
		{"user_name", "UserName"},
		{"a_b_c", "ABC"},
		{"single", "Single"},
		{"", ""},
		{"already", "Already"},
		{"_leading", "Leading"},
		{"trailing_", "Trailing"},
	}

	for _, tt := range tests {
		result := ToUpperCamelCase(tt.input)
		if result != tt.expected {
			t.Errorf("ToUpperCamelCase(%q) 期望 %q，实际 %q", tt.input, tt.expected, result)
		}
	}
}

func TestToLowerCamelCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello_world", "helloWorld"},
		{"user_name", "userName"},
		{"a_b_c", "aBC"},
		{"single", "single"},
		{"", ""},
		{"already", "already"},
		{"_leading", "Leading"},
		{"trailing_", "trailing"},
	}

	for _, tt := range tests {
		result := ToLowerCamelCase(tt.input)
		if result != tt.expected {
			t.Errorf("ToLowerCamelCase(%q) 期望 %q，实际 %q", tt.input, tt.expected, result)
		}
	}
}

func TestToUpperFirst(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "Hello"},
		{"world", "World"},
		{"a", "A"},
		{"", ""},
		{"Already", "Already"},
		{"123abc", "123abc"},
	}

	for _, tt := range tests {
		result := ToUpperFirst(tt.input)
		if result != tt.expected {
			t.Errorf("ToUpperFirst(%q) 期望 %q，实际 %q", tt.input, tt.expected, result)
		}
	}
}

func TestCompactJson(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		hasError bool
	}{
		// 正常 JSON 压缩
		{
			`{"name": "张三", "age": 25}`,
			`{"name":"张三","age":25}`,
			false,
		},
		// 带换行的 JSON
		{
			"{\n  \"key\": \"value\"\n}",
			`{"key":"value"}`,
			false,
		},
		// 空字符串
		{
			"",
			"",
			false,
		},
		// 无效 JSON
		{
			"not json",
			"",
			true,
		},
		// 嵌套 JSON
		{
			`{"a": {"b": 1}}`,
			`{"a":{"b":1}}`,
			false,
		},
	}

	for _, tt := range tests {
		result, err := CompactJson(tt.input)
		if tt.hasError {
			if err == nil {
				t.Errorf("CompactJson(%q) 期望返回错误，实际无错误", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("CompactJson(%q) 未期望错误，实际 %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("CompactJson(%q) 期望 %q，实际 %q", tt.input, tt.expected, result)
			}
		}
	}
}

func TestHasPhone(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "138⭕️0138000", want: true},
		{input: "联系电话：13800138000", want: true},
		{input: "联系电话：１３８００１３８０００", want: true},
		{input: "联系电话：1,2,800138000", want: false},
		{input: "联系电话：15321985855", want: true},
		{input: "联系电话：①53219858⑳", want: true},
		{input: "联系电话：一53219858⑳", want: true},
		{input: "联系电话：	⒈53219858⑳", want: true},
		{input: "联系电话：", want: false},
	}

	for _, tt := range tests {
		if got := HasPhone(tt.input); got != tt.want {
			t.Errorf("HasPhone(%q) = %t, want %t", tt.input, got, tt.want)
		}
	}

}

func TestHasWechat(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "微信号：north_test-01", want: true},
		{input: "微訊號：north_test-01", want: true},
		{input: "绿泡泡：north_test-01", want: true},
		{input: "綠泡泡：north_test-01", want: true},
		{input: "加V：wxid_abc123", want: true},
		{input: "VX：Ｌａｚｙｅｒ＿０１", want: true},
		{input: "+v _north", want: true},
		{input: "north_test-01", want: false},
		{input: "微信号：123456", want: false},
		{input: "微信号：-north", want: false},
		{input: "微信号：abcde", want: false},
		{input: "微信号：north.test", want: false},
		{input: "微信号：north_01-test1234567", want: true},
		{input: "微信号：xabcdefghijklmnopqrstuv", want: false},
		{input: "微信号：Lazyer@01", want: true},
		{input: "", want: false},
	}

	for _, tt := range tests {
		if got := HasWechat(tt.input); got != tt.want {
			t.Errorf("HasWechat(%q) = %t, want %t", tt.input, got, tt.want)
		}
	}
}
