package parser

import (
	"bufio"
	"errors"
	"fmt"
)

// ErrorCode 匯入錯誤代碼。代碼為固定字串，可供程式判斷與統計；訊息文字可能調整，請勿比對訊息。
type ErrorCode string

const (
	CodeInvalidDate       ErrorCode = "INVALID_DATE"       // 日期格式不符或日期不存在
	CodeInvalidNumber     ErrorCode = "INVALID_NUMBER"     // 數值欄位不是有效數字
	CodeMissingField      ErrorCode = "MISSING_FIELD"      // 欄位數不足或缺少必要欄位
	CodeInvalidFormat     ErrorCode = "INVALID_FORMAT"     // 資料列或檔案內容格式錯誤
	CodeUnsupportedFormat ErrorCode = "UNSUPPORTED_FORMAT" // 無法識別的檔案格式
	CodeEmptyFile         ErrorCode = "EMPTY_FILE"         // 檔案沒有內容
	CodeLineTooLong       ErrorCode = "LINE_TOO_LONG"      // 單行超過讀取上限
	CodeReadError         ErrorCode = "READ_ERROR"         // 讀取輸入時發生 I/O 錯誤
)

// ImportError 帶錯誤代碼的匯入錯誤。
// 以 errors.As 取出後可讀取 Code、Line、Field、Value。
type ImportError struct {
	Code    ErrorCode `json:"code"`
	Line    int       `json:"line,omitempty"`  // 行號或第幾筆紀錄；0 表示不適用
	Field   string    `json:"field,omitempty"` // 發生錯誤的欄位名稱
	Value   string    `json:"value,omitempty"` // 造成錯誤的原始值
	Message string    `json:"message"`         // 給人看的說明
	cause   error
}

// Error 格式：[代碼] 第 N 行 欄位 "值": 說明
func (e *ImportError) Error() string {
	s := "[" + string(e.Code) + "]"
	if e.Line > 0 {
		s += fmt.Sprintf(" 第 %d 行", e.Line)
	}
	if e.Field != "" {
		s += " " + e.Field
	}
	if e.Value != "" {
		s += fmt.Sprintf(" %q", e.Value)
	}
	return s + ": " + e.Message
}

// Unwrap 回傳底層錯誤（例如 strconv 或 I/O 錯誤）
func (e *ImportError) Unwrap() error { return e.cause }

// asImportError 把任意 error 轉成 *ImportError 的副本；不是 ImportError 時以 fallback 代碼包裝。
func asImportError(err error, fallback ErrorCode) *ImportError {
	var ie *ImportError
	if errors.As(err, &ie) {
		c := *ie
		return &c
	}
	return &ImportError{Code: fallback, Message: err.Error(), cause: err}
}

// withField 補上欄位名稱（原本已有欄位名稱時不覆蓋）
func withField(err error, field string) error {
	ie := asImportError(err, CodeInvalidFormat)
	if ie.Field == "" {
		ie.Field = field
	}
	return ie
}

// withLine 補上行號
func withLine(err error, line int) *ImportError {
	ie := asImportError(err, CodeInvalidFormat)
	ie.Line = line
	return ie
}

// scanError 把 bufio.Scanner 的錯誤轉成 ImportError。
// lastLine 是最後成功讀到的行號，出錯的是下一行。
func scanError(err error, lastLine int) *ImportError {
	ie := &ImportError{Code: CodeReadError, Line: lastLine + 1, Message: "讀取失敗: " + err.Error(), cause: err}
	if errors.Is(err, bufio.ErrTooLong) {
		ie.Code = CodeLineTooLong
		ie.Message = "單行超過讀取上限 (64KB)"
	}
	return ie
}

// addError 同時記錄文字訊息與帶代碼的明細
func (r *HISImportResult) addError(ie *ImportError) {
	r.Errors = append(r.Errors, ie.Error())
	r.ErrorDetails = append(r.ErrorDetails, *ie)
}

// addError 同時記錄文字訊息與帶代碼的明細
func (r *ImportResult) addError(ie *ImportError) {
	r.Errors = append(r.Errors, ie.Error())
	r.ErrorDetails = append(r.ErrorDetails, *ie)
}
