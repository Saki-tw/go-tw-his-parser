package parser

import (
	"strings"
	"testing"
)

func TestConvertROCDate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"三碼民國年", "1130115", "2024-01-15"},
		{"三碼民國年前補零", "0990101", "2010-01-01"},
		{"兩碼民國年", "990101", "2010-01-01"},
		{"前後空白", " 1130115 ", "2024-01-15"},
		{"日期後接時間只取前七碼", "1130115123000", "2024-01-15"},
		{"閏年二月二十九日", "1130229", "2024-02-29"},
		{"空字串", "", ""},
		{"長度不足", "113", ""},
		{"年份含非數字", "11A0115", ""},
		{"月份含非數字", "1130A15", ""},
		{"日期含非數字", "11301X5", ""},
		{"全形數字", "１１３０１１５", ""},
		{"月份為零", "1130015", ""},
		{"月份十三", "1131315", ""},
		{"日期為零", "1130100", ""},
		{"二月三十日", "1130230", ""},
		{"非閏年二月二十九日", "1120229", ""},
		{"四月三十一日", "1130431", ""},
		{"民國零年", "0000101", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convertROCDate(tt.in); got != tt.want {
				t.Errorf("convertROCDate(%q) = %q，預期 %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseROCDate(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr string // 非空表示預期失敗，且錯誤訊息須包含此字串
	}{
		{name: "三碼民國年", in: "1130115", want: "2024-01-15"},
		{name: "兩碼民國年", in: "990101", want: "2010-01-01"},
		{name: "民國一年", in: "0010101", want: "1912-01-01"},
		{name: "閏年二月二十九日", in: "1130229", want: "2024-02-29"},
		{name: "前後空白", in: "\t1130115\n", want: "2024-01-15"},
		{name: "空字串", in: "", wantErr: "長度"},
		{name: "五碼", in: "99011", wantErr: "長度"},
		{name: "八碼西元日期", in: "20240115", wantErr: "長度"},
		{name: "含非數字", in: "113-1-5", wantErr: "非數字"},
		{name: "負號", in: "-130115", wantErr: "非數字"},
		{name: "全形數字", in: "１１３", wantErr: "長度"},
		{name: "民國零年", in: "0000101", wantErr: "年份"},
		{name: "月份十三", in: "1131315", wantErr: "有效日期"},
		{name: "二月三十日", in: "1130230", wantErr: "有效日期"},
		{name: "非閏年二月二十九日", in: "1120229", wantErr: "有效日期"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseROCDate(tt.in)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("parseROCDate(%q) = %q，預期回傳 error", tt.in, got)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("parseROCDate(%q) 錯誤訊息 %q 未包含 %q", tt.in, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseROCDate(%q) 非預期錯誤: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("parseROCDate(%q) = %q，預期 %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestExtractPrescriptionFromRecordDate(t *testing.T) {
	tests := []struct {
		name     string
		a17      string
		wantDate string
		wantTime string
		wantErr  bool
	}{
		{name: "日期加時間", a17: "1130115093000", wantDate: "2024-01-15", wantTime: "09:30:00"},
		{name: "只有日期", a17: "1130115", wantDate: "2024-01-15"},
		{name: "空白不視為錯誤", a17: ""},
		{name: "無效日期回傳錯誤", a17: "1130230093000", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &NHIRecord{}
			rec.MB1.A17 = tt.a17
			rx, err := extractPrescriptionFromRecord(rec)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("預期回傳 error，得到 %+v", rx)
				}
				return
			}
			if err != nil {
				t.Fatalf("非預期錯誤: %v", err)
			}
			if rx.DispenseDate != tt.wantDate || rx.DispenseTime != tt.wantTime {
				t.Errorf("日期時間 = %q %q，預期 %q %q", rx.DispenseDate, rx.DispenseTime, tt.wantDate, tt.wantTime)
			}
		})
	}
}

func TestParseNHIClaimCSVInvalidDate(t *testing.T) {
	// d 行第 4 欄為就醫日期；第二筆是 2 月 30 日
	input := "d,09,0001,1130115,A123456789,x,x,x,x,x\n" +
		"d,09,0002,1130230,B123456789,x,x,x,x,x\n"
	result, err := ParseNHIClaimCSV(strings.NewReader(input), false)
	if err != nil {
		t.Fatalf("非預期錯誤: %v", err)
	}
	if len(result.Prescriptions) != 1 || result.Prescriptions[0].DispenseDate != "2024-01-15" {
		t.Errorf("應只匯入第一筆，得到 %+v", result.Prescriptions)
	}
	if result.Failed != 1 || result.Success {
		t.Errorf("Failed = %d、Success = %v，預期 1、false", result.Failed, result.Success)
	}
	if len(result.Errors) != 1 || !strings.Contains(result.Errors[0], "第 2 行") {
		t.Errorf("錯誤訊息應指出第 2 行，得到 %v", result.Errors)
	}
}
