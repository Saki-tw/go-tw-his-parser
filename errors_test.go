package parser

import (
	"errors"
	"strings"
	"testing"
)

// errReader 模擬讀取途中發生 I/O 錯誤
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("模擬讀取失敗") }

// longLine 產生超過 bufio.Scanner 預設上限 (64KB) 的單行內容
func longLine() string { return strings.Repeat("x", 70*1024) }

func TestExtractPrescriptionFromRecordNumbers(t *testing.T) {
	tests := []struct {
		name    string
		mb2     NHIMB2
		want    HISPrescriptionItem
		wantErr string
	}{
		{name: "正常數值", mb2: NHIMB2{P7: "28", P8: "1.5", D27: "14"}, want: HISPrescriptionItem{Quantity: 28, UnitPrice: 1.5, DaysSupply: 14}},
		{name: "前後空白", mb2: NHIMB2{P7: " 28 ", P8: " 1.5 ", D27: " 14 "}, want: HISPrescriptionItem{Quantity: 28, UnitPrice: 1.5, DaysSupply: 14}},
		{name: "空值視為零", mb2: NHIMB2{}, want: HISPrescriptionItem{}},
		{name: "只有空白視為零", mb2: NHIMB2{P7: "  "}, want: HISPrescriptionItem{}},
		{name: "總量非數字", mb2: NHIMB2{P7: "二十八"}, wantErr: "總量"},
		{name: "單價非數字", mb2: NHIMB2{P8: "1,5"}, wantErr: "單價"},
		{name: "天數為小數", mb2: NHIMB2{D27: "14.5"}, wantErr: "天數"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &NHIRecord{MB2s: []NHIMB2{tt.mb2}}
			rx, err := extractPrescriptionFromRecord(rec)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("預期錯誤包含 %q，得到 %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("非預期錯誤: %v", err)
			}
			if got := rx.Items[0]; got != tt.want {
				t.Errorf("得到 %+v，預期 %+v", got, tt.want)
			}
		})
	}
}

func TestParseClaimLinesNumbers(t *testing.T) {
	detail := func(points, copay string) []string {
		f := make([]string, 41)
		f[0], f[3], f[4] = "d", "1130115", "A123456789"
		f[39], f[40] = points, copay
		return f
	}
	if rx, err := parseClaimDetailLine(detail("350", "50")); err != nil || rx.TotalPoints != 350 || rx.Copay != 50 {
		t.Errorf("正常明細行: rx=%+v err=%v", rx, err)
	}
	if _, err := parseClaimDetailLine(detail("abc", "50")); err == nil || !strings.Contains(err.Error(), "合計點數") {
		t.Errorf("合計點數非數字應回傳錯誤，得到 %v", err)
	}
	if _, err := parseClaimDetailLine(detail("350", "x")); err == nil || !strings.Contains(err.Error(), "部分負擔") {
		t.Errorf("部分負擔非數字應回傳錯誤，得到 %v", err)
	}

	item := func(qty, price string) []string {
		return []string{"p", "1", "AC12345100", "測試藥品", "", "", "", qty, price}
	}
	if it, err := parseClaimItemLine(item("28", "1.5")); err != nil || it.Quantity != 28 || it.UnitPrice != 1.5 {
		t.Errorf("正常醫令行: item=%+v err=%v", it, err)
	}
	if _, err := parseClaimItemLine(item("abc", "1.5")); err == nil || !strings.Contains(err.Error(), "總量") {
		t.Errorf("總量非數字應回傳錯誤，得到 %v", err)
	}
	if _, err := parseClaimItemLine(item("28", "abc")); err == nil || !strings.Contains(err.Error(), "單價") {
		t.Errorf("單價非數字應回傳錯誤，得到 %v", err)
	}
}

func TestParseGenericCSVInvalidNumber(t *testing.T) {
	input := "身分證,處方箋號,藥品代碼,數量,天數\n" +
		"A123456789,RX001,AC12345100,28,14\n" +
		"B123456789,RX002,AC12345100,很多,14\n" +
		"C123456789,RX003,AC12345100,,\n"
	result, err := parseGenericCSV(strings.NewReader(input), false)
	if err != nil {
		t.Fatalf("非預期錯誤: %v", err)
	}
	if len(result.Prescriptions) != 2 {
		t.Errorf("應匯入 2 筆處方（第 3 行失敗、第 4 行空值視為零），得到 %d 筆", len(result.Prescriptions))
	}
	if result.Failed != 1 || len(result.Errors) != 1 || !strings.Contains(result.Errors[0], "第 3 行") {
		t.Errorf("Failed = %d、Errors = %v，預期第 3 行失敗一次", result.Failed, result.Errors)
	}
}

func TestScannerErrorIsReported(t *testing.T) {
	t.Run("ParseNHIClaimCSV 單行過長", func(t *testing.T) {
		_, err := ParseNHIClaimCSV(strings.NewReader("t,header\n"+longLine()+"\n"), false)
		if err == nil {
			t.Error("單行超過 Scanner 上限應回傳 error")
		}
	})
	t.Run("parseGenericCSV 單行過長", func(t *testing.T) {
		_, err := parseGenericCSV(strings.NewReader("身分證,姓名\n"+longLine()+"\n"), false)
		if err == nil {
			t.Error("單行超過 Scanner 上限應回傳 error")
		}
	})
	t.Run("ParsePatientCSV 單行過長", func(t *testing.T) {
		result, _ := ParsePatientCSV(strings.NewReader("A123456789,王小明\n" + longLine() + "\n"))
		if len(result.Errors) == 0 {
			t.Error("單行超過 Scanner 上限應記錄在 Errors")
		}
	})
	t.Run("ParseInventoryCSV 單行過長", func(t *testing.T) {
		result, _ := ParseInventoryCSV(strings.NewReader("AC12345100,測試藥品,10\n" + longLine() + "\n"))
		if len(result.Errors) == 0 {
			t.Error("單行超過 Scanner 上限應記錄在 Errors")
		}
	})
	t.Run("ParseNHIDrugFile 單行過長", func(t *testing.T) {
		result, _ := ParseNHIDrugFile(strings.NewReader("AC12345100,測試藥品\n" + longLine() + "\n"))
		if len(result.Errors) == 0 {
			t.Error("單行超過 Scanner 上限應記錄在 Errors")
		}
	})
}

func TestReadErrorIsReported(t *testing.T) {
	if result, _ := ParsePatientCSV(errReader{}); len(result.Errors) == 0 {
		t.Error("ParsePatientCSV 讀取失敗應記錄在 Errors")
	}
	if result, _ := ParseInventoryCSV(errReader{}); len(result.Errors) == 0 {
		t.Error("ParseInventoryCSV 讀取失敗應記錄在 Errors")
	}
	if result, _ := ParseNHIDrugFile(errReader{}); len(result.Errors) == 0 {
		t.Error("ParseNHIDrugFile 讀取失敗應記錄在 Errors")
	}
}

func TestParseInventoryCSVInvalidNumber(t *testing.T) {
	input := "AC12345100,測試藥品,10,5,供應商,1.5\n" +
		"AC12345200,另一藥品,十,5,供應商,1.5\n"
	result, items := ParseInventoryCSV(strings.NewReader(input))
	if len(items) != 1 || items[0].CurrentStock != 10 || items[0].MinStock != 5 || items[0].UnitPrice != 1.5 {
		t.Errorf("應只匯入第一筆，得到 %+v", items)
	}
	if result.Success != 1 || len(result.Errors) != 1 || !strings.Contains(result.Errors[0], "第 2 行") {
		t.Errorf("Success = %d、Errors = %v，預期第 2 行失敗", result.Success, result.Errors)
	}
}
