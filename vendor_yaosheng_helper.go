package parser

import (
	"golang.org/x/text/encoding/traditionalchinese"
)

// ============================================================================
// 編碼處理輔助函數
// ============================================================================

// decodeBig5Resilient 寬容式 Big5 解碼
// 無效的位元組序列會被換成 Unicode 替換字元 (U+FFFD)，其餘內容照常解碼，
// 不會因為一個難字就讓整個檔案解析失敗。
func decodeBig5Resilient(b []byte) (string, error) {
	// x/text 的 Big5 解碼器本身就會把無效序列換成 U+FFFD，
	// Bytes 也會自行處理輸出緩衝區的擴充，不需要手動迴圈。
	decoded, err := traditionalchinese.Big5.NewDecoder().Bytes(b)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
