package parser

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// TestDecodeBig5ResilientTerminates 確認遇到大量無效位元組時解碼會結束，
// 而不是卡在輸出緩衝不足的無窮迴圈。
func TestDecodeBig5ResilientTerminates(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
		want  string // 空字串表示只檢查會結束
	}{
		{name: "空內容", input: nil, want: ""},
		{name: "純 ASCII", input: []byte("D,1,ABC"), want: "D,1,ABC"},
		{name: "正常 Big5", input: []byte{0xA4, 0xA4, 0xA4, 0xE5}, want: "中文"},
		{name: "單一無效位元組", input: []byte{0xFF}},
		{name: "結尾是被截斷的前導位元組", input: []byte{'A', 0xA4}},
		{name: "整段都是無效位元組", input: bytes.Repeat([]byte{0xFF}, 64)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			type out struct {
				s   string
				err error
			}
			done := make(chan out, 1)
			go func() {
				s, err := decodeBig5Resilient(tt.input)
				done <- out{s, err}
			}()

			select {
			case got := <-done:
				if got.err != nil {
					t.Fatalf("不應回傳錯誤: %v", got.err)
				}
				if tt.want != "" && got.s != tt.want {
					t.Errorf("got %q, want %q", got.s, tt.want)
				}
				if len(tt.input) > 0 && got.s == "" {
					t.Errorf("有輸入卻得到空字串")
				}
			case <-time.After(3 * time.Second):
				t.Fatal("decodeBig5Resilient 沒有結束（無窮迴圈）")
			}
		})
	}
}

// TestBuildVisionColumnMapping 確認展望標題行的欄位比對有固定優先順序，
// 不會被後面名稱相近的欄位蓋掉。
func TestBuildVisionColumnMapping(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		want    map[string]int
	}{
		{
			name:    "就診日期不被出生日期蓋掉",
			headers: []string{"類別", "案件分類", "流水號", "就診日期", "身分證號", "姓名", "出生日期"},
			want:    map[string]int{"case_type": 1, "seq_no": 2, "visit_date": 3, "national_id": 4, "name": 5},
		},
		{
			name:    "合計點數優先於其他點數欄",
			headers: []string{"類別", "案件分類", "流水號", "藥費點數", "合計點數", "診察費點數", "部分負擔"},
			want:    map[string]int{"total_points": 4, "copay": 6},
		},
		{
			name:    "只有一個點數欄時仍可比對",
			headers: []string{"類別", "案件", "流水號", "點數"},
			want:    map[string]int{"case_type": 1, "seq_no": 2, "total_points": 3},
		},
		{
			name:    "流水號優先於醫令序號",
			headers: []string{"類別", "醫令序號", "流水號"},
			want:    map[string]int{"seq_no": 2},
		},
		{
			name:    "標題前後有空白",
			headers: []string{" 類別 ", " 案件分類 ", " 姓名 "},
			want:    map[string]int{"case_type": 1, "name": 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildVisionColumnMapping(tt.headers)
			for key, wantIdx := range tt.want {
				gotIdx, ok := got[key]
				if !ok {
					t.Errorf("%s: 沒有比對到，預期欄位 %d", key, wantIdx)
					continue
				}
				if gotIdx != wantIdx {
					t.Errorf("%s: got 欄位 %d (%q), want 欄位 %d (%q)",
						key, gotIdx, tt.headers[gotIdx], wantIdx, tt.headers[wantIdx])
				}
			}
		})
	}
}

// TestDetectVendorXMLFields 確認以 XML 欄位判斷廠商的規則。
func TestDetectVendorXMLFields(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    HISVendor
	}{
		{name: "d23 為看診大師", content: `<?xml version="1.0"?><RECS><d23>0912</d23></RECS>`, want: VendorDrMaster},
		{name: "只有 d24 也是看診大師", content: `<?xml version="1.0"?><RECS><d22>地址</d22><d24>聯絡人</d24></RECS>`, want: VendorDrMaster},
		{name: "自閉合的 d24", content: `<?xml version="1.0"?><RECS><d24/></RECS>`, want: VendorDrMaster},
		{name: "d22 為展望", content: `<?xml version="1.0"?><RECS><d22>地址</d22></RECS>`, want: VendorVision},
		{name: "無特有欄位為健保署標準", content: `<?xml version="1.0"?><RECS><d1>1</d1></RECS>`, want: VendorNHI},
		{name: "source 屬性優先", content: `<?xml version="1.0"?><RECS source="vision"><d23>0912</d23></RECS>`, want: VendorVision},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := detectVendor([]byte(tt.content), "upload.xml"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestParseHISFileAutoKeepsVendorError 確認偵測到的廠商解析失敗、
// 通用格式也救不回來時，回報的是原廠商解析器的錯誤，而不是通用 CSV 的錯誤。
func TestParseHISFileAutoKeepsVendorError(t *testing.T) {
	const broken = `<?xml version="1.0" encoding="UTF-8"?><RECS><REC><d1>1</d1>`

	wantResult, wantErr := ParseHISFileByVendor(strings.NewReader(broken), "upload.xml", VendorNHI)
	gotResult, gotErr := ParseHISFileAuto(strings.NewReader(broken), "upload.xml")

	if (gotErr == nil) != (wantErr == nil) {
		t.Fatalf("錯誤狀態不同: auto=%v, nhi=%v", gotErr, wantErr)
	}
	if gotErr != nil && gotErr.Error() != wantErr.Error() {
		t.Errorf("auto 錯誤 %q, 預期為健保署解析器的錯誤 %q", gotErr, wantErr)
	}
	if (gotResult == nil) != (wantResult == nil) {
		t.Fatalf("結果是否為 nil 不同: auto=%v, nhi=%v", gotResult, wantResult)
	}
	if gotResult != nil && strings.Join(gotResult.Errors, "|") != strings.Join(wantResult.Errors, "|") {
		t.Errorf("auto 的錯誤清單 %q, 預期 %q", gotResult.Errors, wantResult.Errors)
	}
}
