package parser

import (
	"os"
	"strings"
	"testing"
)

func TestWebsiteDemoSampleData(t *testing.T) {
	htmlBytes, err := os.ReadFile("docs/index.html")
	if err != nil {
		t.Fatalf("讀取 docs/index.html 失敗: %v", err)
	}
	html := string(htmlBytes)

	const marker = "const sampleData = `"
	start := strings.Index(html, marker)
	if start == -1 {
		t.Fatal("docs/index.html 找不到 sampleData")
	}
	rest := html[start+len(marker):]
	end := strings.Index(rest, "`;")
	if end == -1 {
		t.Fatal("docs/index.html 的 sampleData 未正確結尾")
	}
	sample := rest[:end]

	result, err := ParseHISFileAuto(strings.NewReader(sample), "input.txt")
	if err != nil {
		t.Fatalf("ParseHISFileAuto 失敗: %v", err)
	}
	if !result.Success || result.Failed != 0 || len(result.Errors) != 0 {
		t.Fatalf("範例資料應無錯誤，得到 success=%v failed=%d errors=%v", result.Success, result.Failed, result.Errors)
	}
	if result.SourceType != "csv" || result.SourceVendor != "nhi" {
		t.Errorf("來源 = %s/%s，預期 csv/nhi", result.SourceType, result.SourceVendor)
	}
	if len(result.Patients) != 2 {
		t.Fatalf("病患數 = %d，預期 2：%#v", len(result.Patients), result.Patients)
	}
	if result.Patients[0].NationalID != "A123456789" || result.Patients[0].Name != "王小明" {
		t.Errorf("第 1 位病患 = %+v，預期 A123456789/王小明", result.Patients[0])
	}
	if result.Patients[1].NationalID != "B234567890" || result.Patients[1].Name != "李小華" {
		t.Errorf("第 2 位病患 = %+v，預期 B234567890/李小華", result.Patients[1])
	}
	if len(result.Prescriptions) != 2 {
		t.Fatalf("處方數 = %d，預期 2：%#v", len(result.Prescriptions), result.Prescriptions)
	}

	rx1 := result.Prescriptions[0]
	if rx1.PatientID != "A123456789" || rx1.PrescriptionNo != "01" || rx1.DispenseDate != "2025-03-15" || rx1.VisitType != "08" {
		t.Errorf("第 1 筆處方基本欄位不符: %+v", rx1)
	}
	if rx1.TotalPoints != 850 || rx1.Copay != 0 || len(rx1.Items) != 3 {
		t.Errorf("第 1 筆處方點數/項目不符: points=%v copay=%v items=%d", rx1.TotalPoints, rx1.Copay, len(rx1.Items))
	}
	if rx1.Items[0].DrugCode != "AC12345100" || rx1.Items[0].DrugName != "AMLODIPINE 5MG" || rx1.Items[0].Quantity != 28 || rx1.Items[0].UnitPrice != 1.5 {
		t.Errorf("第 1 筆處方第 1 項不符: %+v", rx1.Items[0])
	}

	rx2 := result.Prescriptions[1]
	if rx2.PatientID != "B234567890" || rx2.PrescriptionNo != "02" || rx2.DispenseDate != "2025-03-15" || rx2.VisitType != "01" {
		t.Errorf("第 2 筆處方基本欄位不符: %+v", rx2)
	}
	if rx2.TotalPoints != 320 || rx2.Copay != 50 || len(rx2.Items) != 2 {
		t.Errorf("第 2 筆處方點數/項目不符: points=%v copay=%v items=%d", rx2.TotalPoints, rx2.Copay, len(rx2.Items))
	}
	if rx2.Items[0].DrugCode != "AC45678100" || rx2.Items[0].DrugName != "LISINOPRIL 10MG" || rx2.Items[0].Quantity != 14 || rx2.Items[0].UnitPrice != 2.0 {
		t.Errorf("第 2 筆處方第 1 項不符: %+v", rx2.Items[0])
	}
}
