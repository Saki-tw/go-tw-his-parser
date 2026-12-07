package parser

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
)

// codeOf 取出 error 的代碼；不是 ImportError 時回傳空字串
func codeOf(err error) ErrorCode {
	var ie *ImportError
	if errors.As(err, &ie) {
		return ie.Code
	}
	return ""
}

func TestErrorCodesFromHelpers(t *testing.T) {
	tests := []struct {
		name string
		call func() error
		want ErrorCode
	}{
		{"日期長度不符", func() error { _, err := parseROCDate("113"); return err }, CodeInvalidDate},
		{"日期不存在", func() error { _, err := parseROCDate("1130230"); return err }, CodeInvalidDate},
		{"數值非數字", func() error { _, err := parseFloatField("總量", "abc"); return err }, CodeInvalidNumber},
		{"整數為小數", func() error { _, err := parseIntField("天數", "1.5"); return err }, CodeInvalidNumber},
		{"明細行欄位不足", func() error { _, err := parseClaimDetailLine([]string{"d"}); return err }, CodeMissingField},
		{"醫令行欄位不足", func() error { _, err := parseClaimItemLine([]string{"p"}); return err }, CodeMissingField},
		{"無法識別的格式", func() error { _, err := ParseHISFile(strings.NewReader("hello"), "x.txt"); return err }, CodeUnsupportedFormat},
		{"讀取失敗", func() error { _, err := ParseHISFile(errReader{}, "x.csv"); return err }, CodeReadError},
		{"空檔案", func() error { _, err := parseGenericCSV(strings.NewReader(""), false); return err }, CodeEmptyFile},
		{"XML 格式錯誤", func() error { _, err := ParseNHIUploadXML(strings.NewReader("<RECS><REC>"), false); return err }, CodeInvalidFormat},
		{"單行過長", func() error {
			_, err := ParseNHIClaimCSV(strings.NewReader("t,h\n"+longLine()+"\n"), false)
			return err
		}, CodeLineTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil {
				t.Fatal("預期回傳 error")
			}
			if got := codeOf(err); got != tt.want {
				t.Errorf("代碼 = %q，預期 %q（錯誤：%v）", got, tt.want, err)
			}
			if !strings.HasPrefix(err.Error(), "["+string(tt.want)+"]") {
				t.Errorf("錯誤訊息應以 [%s] 開頭，得到 %q", tt.want, err.Error())
			}
		})
	}
}

func TestImportErrorKeepsCauseAndField(t *testing.T) {
	_, err := parseFloatField("單價", "1,5")
	var ie *ImportError
	if !errors.As(err, &ie) {
		t.Fatalf("應為 *ImportError，得到 %T", err)
	}
	if ie.Field != "單價" || ie.Value != "1,5" {
		t.Errorf("Field = %q、Value = %q，預期 單價、1,5", ie.Field, ie.Value)
	}
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Error("應可用 errors.Is 追到 strconv.ErrSyntax")
	}
}

func TestHISImportResultErrorDetails(t *testing.T) {
	input := "d,09,0001,1130115,A123456789,x,x,x,x,x\n" +
		"d,09,0002,1130230,B123456789,x,x,x,x,x\n" +
		"d,09\n"
	result, err := ParseNHIClaimCSV(strings.NewReader(input), false)
	if err != nil {
		t.Fatalf("非預期錯誤: %v", err)
	}
	want := []struct {
		code  ErrorCode
		line  int
		field string
	}{
		{CodeInvalidDate, 2, "就醫日期"},
		{CodeMissingField, 3, ""},
	}
	if len(result.ErrorDetails) != len(want) || len(result.Errors) != len(want) {
		t.Fatalf("ErrorDetails %d 筆、Errors %d 筆，預期各 %d 筆：%v", len(result.ErrorDetails), len(result.Errors), len(want), result.Errors)
	}
	for i, w := range want {
		got := result.ErrorDetails[i]
		if got.Code != w.code || got.Line != w.line || got.Field != w.field {
			t.Errorf("第 %d 筆 = {%s %d %q}，預期 {%s %d %q}", i, got.Code, got.Line, got.Field, w.code, w.line, w.field)
		}
		if result.Errors[i] != got.Error() {
			t.Errorf("Errors[%d] = %q，應與 ErrorDetails 的文字 %q 相同", i, result.Errors[i], got.Error())
		}
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("JSON 序列化失敗: %v", err)
	}
	if !strings.Contains(string(data), `"error_details":[{"code":"INVALID_DATE","line":2,"field":"就醫日期","value":"1130230"`) {
		t.Errorf("JSON 應包含 error_details 與代碼，得到 %s", data)
	}
}

func TestImportResultErrorDetails(t *testing.T) {
	result, _ := ParseInventoryCSV(strings.NewReader("AC12345100,測試藥品,十\nAC12345200\nAC12345300,,5\n"))
	want := []ErrorCode{CodeInvalidNumber, CodeInvalidFormat, CodeMissingField}
	if len(result.ErrorDetails) != len(want) {
		t.Fatalf("ErrorDetails = %v，預期 %d 筆", result.Errors, len(want))
	}
	for i, code := range want {
		if got := result.ErrorDetails[i]; got.Code != code || got.Line != i+1 {
			t.Errorf("第 %d 筆 = {%s 行 %d}，預期 {%s 行 %d}", i, got.Code, got.Line, code, i+1)
		}
	}

	result, _ = ParsePatientCSV(errReader{})
	if len(result.ErrorDetails) != 1 || result.ErrorDetails[0].Code != CodeReadError {
		t.Errorf("讀取失敗應為 READ_ERROR，得到 %v", result.Errors)
	}
}
