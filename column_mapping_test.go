package parser

import (
	"reflect"
	"strings"
	"testing"
)

func TestBuildColumnMapping(t *testing.T) {
	tests := []struct {
		name    string
		headers []string
		want    map[string]int
	}{
		{
			name:    "標準中文表頭",
			headers: []string{"身分證", "姓名", "生日", "電話", "藥品代碼", "藥品名稱", "數量", "天數", "處方箋號", "就診日期"},
			want: map[string]int{
				"national_id": 0, "name": 1, "birthday": 2, "phone": 3, "drug_code": 4,
				"drug_name": 5, "quantity": 6, "days": 7, "prescription_no": 8, "visit_date": 9,
			},
		},
		{
			name:    "標準英文表頭",
			headers: []string{"national_id", "name", "birthday", "phone", "drug_code", "drug_name", "quantity", "days", "prescription_no", "visit_date"},
			want: map[string]int{
				"national_id": 0, "name": 1, "birthday": 2, "phone": 3, "drug_code": 4,
				"drug_name": 5, "quantity": 6, "days": 7, "prescription_no": 8, "visit_date": 9,
			},
		},
		{
			name:    "drug_name 不可蓋掉姓名欄",
			headers: []string{"patient_name", "drug_name"},
			want:    map[string]int{"name": 0, "drug_name": 1},
		},
		{
			name:    "birthday 不可被當成天數欄",
			headers: []string{"姓名", "birthday"},
			want:    map[string]int{"name": 0, "birthday": 1},
		},
		{
			name:    "diagnosis_code 不可蓋掉藥品代碼欄",
			headers: []string{"drug_code", "diagnosis_code"},
			want:    map[string]int{"drug_code": 0},
		},
		{
			name:    "hospital_id 不可蓋掉身分證欄",
			headers: []string{"身分證", "hospital_id"},
			want:    map[string]int{"national_id": 0, "hospital": 1},
		},
		{
			name:    "update_time 不可被當成日期欄",
			headers: []string{"update_time", "type"},
			want:    map[string]int{"visit_type": 1},
		},
		{
			name:    "重複表頭以第一欄為準",
			headers: []string{"姓名", "姓名", "電話", "電話"},
			want:    map[string]int{"name": 0, "phone": 2},
		},
		{
			name:    "完全相符優先於部分相符",
			headers: []string{"藥品名稱備註", "藥品名稱"},
			want:    map[string]int{"drug_name": 1},
		},
		{
			name:    "大小寫、空白與分隔符號",
			headers: []string{" Drug Code ", "QTY", "Patient-Name", "RX NO"},
			want:    map[string]int{"drug_code": 0, "quantity": 1, "name": 2, "prescription_no": 3},
		},
		{
			name:    "第一欄帶 UTF-8 BOM",
			headers: []string{"\xef\xbb\xbfnational_id", "name"},
			want:    map[string]int{"national_id": 0, "name": 1},
		},
		{
			name:    "中英混合表頭",
			headers: []string{"病患ID", "藥品code", "birth_date", "visit_date"},
			want:    map[string]int{"national_id": 0, "drug_code": 1, "birthday": 2, "visit_date": 3},
		},
		{
			name:    "空白與無法辨識的表頭",
			headers: []string{"", "   ", "備註", "foo"},
			want:    map[string]int{},
		},
		{
			name:    "沒有表頭",
			headers: nil,
			want:    map[string]int{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildColumnMapping(tt.headers)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("buildColumnMapping(%q)\n得到 %v\n預期 %v", tt.headers, got, tt.want)
			}
		})
	}
}

// 畸形表頭的整體行為：藥品名稱欄不可被當成病患姓名。
func TestParseGenericCSVMalformedHeader(t *testing.T) {
	input := "\xef\xbb\xbfNational_ID, Patient_Name ,Birthday,Drug_Code,Drug_Name,Qty,Days,Rx_No\n" +
		"A123456789,王小明,0800101,AC12345100,測試藥品,28,14,RX001\n"
	result, err := parseGenericCSV(strings.NewReader(input), false)
	if err != nil {
		t.Fatalf("非預期錯誤: %v", err)
	}
	if len(result.Patients) != 1 || len(result.Prescriptions) != 1 {
		t.Fatalf("應有 1 位病患、1 筆處方，得到 %d、%d（Errors=%v）", len(result.Patients), len(result.Prescriptions), result.Errors)
	}
	p := result.Patients[0]
	if p.Name != "王小明" || p.Birthday != "1991-01-01" {
		t.Errorf("病患 = %+v，預期姓名 王小明、生日 1991-01-01", p)
	}
	item := result.Prescriptions[0].Items[0]
	if item.DrugName != "測試藥品" || item.Quantity != 28 || item.DaysSupply != 14 {
		t.Errorf("藥品項目 = %+v", item)
	}
}
