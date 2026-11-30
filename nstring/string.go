package nstring

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// 首字母大写驼峰
func ToUpperCamelCase(str string) string {
	if len(str) == 0 {
		return ""
	}
	strArr := strings.Split(str, "_")
	var sb bytes.Buffer
	for _, s := range strArr {
		if len(s) == 0 {
			continue
		}
		sb.WriteString(strings.ToUpper(s[0:1]) + s[1:])
	}
	return sb.String()
}

// 首字母小写驼峰
func ToLowerCamelCase(str string) string {
	if len(str) == 0 {
		return ""
	}
	strArr := strings.Split(str, "_")
	var sb bytes.Buffer
	for n, s := range strArr {
		if len(s) == 0 {
			continue
		}
		if n == 0 {
			sb.WriteString(s)
		} else {
			sb.WriteString(strings.ToUpper(s[0:1]) + s[1:])
		}
	}
	return sb.String()
}

// 首字母大写
func ToUpperFirst(str string) string {
	if len(str) == 0 {
		return ""
	}
	return strings.ToUpper(str[0:1]) + str[1:]
}

// 压缩json
func CompactJson(jsonStr string) (string, error) {
	if jsonStr == "" {
		return "", nil
	}
	jsonStr = strings.ReplaceAll(jsonStr, "\n", "")

	// 压缩json
	var requestBuffer bytes.Buffer
	if err := json.Compact(&requestBuffer, []byte(jsonStr)); err != nil {
		return "", errors.New("json压缩失败: " + err.Error())
	}
	return requestBuffer.String(), nil
}

var phoneRe = regexp.MustCompile(`(^|[^0-9])(1[3-9][0-9]{9})($|[^0-9])`)
var wechatRe = regexp.MustCompile(`(^|[^A-Za-z0-9_-])([A-Za-z_][A-Za-z0-9_-]{5,19})($|[^A-Za-z0-9_-])`)
var wechatMarkerRe = regexp.MustCompile(`(?i)(微信|微訊|绿泡泡|綠泡泡|vx|\+v|加v)`)

func HasPhone(str string) bool {
	if str == "" {
		return false
	}
	str = norm.NFKC.String(str)

	// 将中文数字转换为阿拉伯数字
	str = ConvertDigits(str)

	// 移除标点符号
	// str = RemovePunct(str)
	//保留数字
	str = KeepDigits(str)
	return phoneRe.MatchString(str)
}

// HasWechat 检查字符串中是否包含微信标识和符合格式的微信号。
func HasWechat(str string) bool {
	if str == "" {
		return false
	}
	str = norm.NFKC.String(str)
	return wechatMarkerRe.MatchString(str) && wechatRe.MatchString(str)
}

// 移除标点符号，只保留字母和数字汉字
func RemovePunct(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

// 包级变量：只构建一次，全局复用
var cnDigitReplacer = strings.NewReplacer(
	"零", "0", "〇", "0", "⭕️", "0", "o", "O", "O", "0",
	"一", "1", "壹", "1", "弌", "1", "1️⃣", "1",
	"二", "2", "贰", "2", "貳", "2", "两", "2", "兩", "2", "弍", "2", "2️⃣", "2",
	"三", "3", "叁", "3", "參", "3", "叄", "3", "弎", "3", "3️⃣", "3",
	"四", "4", "肆", "4", "4️⃣", "4",
	"五", "5", "伍", "5", "5️⃣", "5",
	"六", "6", "陆", "6", "陸", "6", "6️⃣", "6",
	"七", "7", "柒", "7", "7️⃣", "7",
	"八", "8", "捌", "8", "8️⃣", "8",
	"九", "9", "玖", "9", "9️⃣", "9",
	"十", "10", "拾", "10", "🔟", "10",
)

// ConvertChineseDigits 把字符串中的中文数字字符替换为阿拉伯数字字符，
// 非数字字符（标点、字母、单位字如"十百千"）原样保留。
func ConvertDigits(s string) string {
	return cnDigitReplacer.Replace(s)
}

// 只保留数字
func KeepDigits(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9': // 半角
			return r
		}
		return -1
	}, s)
}
