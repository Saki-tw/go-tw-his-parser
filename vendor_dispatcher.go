// Package parser HIS 廠商解析器分配器
// 統一處理不同 HIS 廠商的檔案解析
package parser

import (
	"fmt"
	"io"
	"strings"
)

// HISVendor 支援的 HIS 廠商
type HISVendor string

const (
	VendorAuto     HISVendor = "auto"     // 自動偵測
	VendorNHI      HISVendor = "nhi"      // 健保署標準格式
	VendorYaosheng HISVendor = "yaosheng" // 耀聖
	VendorVision   HISVendor = "vision"   // 展望
	VendorDrMaster HISVendor = "drmaster" // 看診大師
	VendorGeneric  HISVendor = "generic"  // 通用格式
)

// VendorInfo 廠商資訊
type VendorInfo struct {
	Code        HISVendor `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Formats     []string  `json:"formats"` // 支援的格式
}

// GetSupportedVendors 取得支援的廠商列表
func GetSupportedVendors() []VendorInfo {
	return []VendorInfo{
		{
			Code:        VendorAuto,
			Name:        "自動偵測",
			Description: "系統自動判斷檔案格式與來源",
			Formats:     []string{"xml", "csv", "txt", "dat"},
		},
		{
			Code:        VendorNHI,
			Name:        "健保署標準",
			Description: "健保署每日上傳 XML / 月申報 CSV",
			Formats:     []string{"xml", "csv"},
		},
		{
			Code:        VendorYaosheng,
			Name:        "耀聖 HIS",
			Description: "耀聖資訊 HIS 系統匯出檔案",
			Formats:     []string{"xml", "csv", "dat", "txt"},
		},
		{
			Code:        VendorVision,
			Name:        "展望 HIS",
			Description: "展望亞洲 HIS 系統匯出檔案",
			Formats:     []string{"xml", "csv"},
		},
		{
			Code:        VendorDrMaster,
			Name:        "看診大師",
			Description: "看診大師 HIS 系統匯出檔案",
			Formats:     []string{"xml", "csv", "txt"},
		},
		{
			Code:        VendorGeneric,
			Name:        "通用格式",
			Description: "標準 CSV 格式（自動欄位對應）",
			Formats:     []string{"csv", "txt"},
		},
	}
}

// ParseHISFileByVendor 根據指定廠商解析 HIS 檔案
func ParseHISFileByVendor(r io.Reader, filename string, vendor HISVendor) (*HISImportResult, error) {
	switch vendor {
	case VendorYaosheng:
		return ParseYaoshengFile(r, filename)

	case VendorVision:
		return ParseVisionFile(r, filename)

	case VendorDrMaster:
		return ParseDrMasterFile(r, filename)

	case VendorNHI:
		return ParseHISFile(r, filename) // 使用原有的健保署標準解析器

	case VendorGeneric:
		content, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		return parseGenericCSV(strings.NewReader(string(content)), detectBig5(content))

	case VendorAuto:
		fallthrough
	default:
		// 自動偵測
		return ParseHISFileAuto(r, filename)
	}
}

// detectVendor 偵測 HIS 廠商
func detectVendor(content []byte, filename string) HISVendor {
	contentStr := string(content)
	lowerFilename := strings.ToLower(filename)

	// 1. 優先檢查 XML Root Attribute (最準確)
	if strings.Contains(contentStr, "<RECS") {
		// 檢查是否有 source 屬性 (假設未來會加入)
		if strings.Contains(contentStr, `source="vision"`) || strings.Contains(contentStr, `source="Vision"`) {
			return VendorVision
		}
		if strings.Contains(contentStr, `source="yaosheng"`) || strings.Contains(contentStr, `source="Yaosheng"`) {
			return VendorYaosheng
		}
	}

	// 2. 檢查檔名特徵 (次要準確)
	if strings.Contains(lowerFilename, "yaosheng") ||
		strings.Contains(lowerFilename, "耀聖") ||
		strings.Contains(lowerFilename, "ys_") {
		return VendorYaosheng
	}

	if strings.Contains(lowerFilename, "vision") ||
		strings.Contains(lowerFilename, "展望") ||
		strings.Contains(lowerFilename, "vs_") {
		return VendorVision
	}

	if strings.Contains(lowerFilename, "drmaster") ||
		strings.Contains(lowerFilename, "看診大師") ||
		strings.Contains(lowerFilename, "dm_") {
		return VendorDrMaster
	}

	// 3. 根據內容特徵判斷 (特徵撞車風險高，需嚴謹)

	// DAT 格式 (耀聖特有)
	if strings.HasSuffix(lowerFilename, ".dat") {
		return VendorYaosheng
	}

	// 看診大師使用 | 分隔符且無逗號 (簡單特徵)
	if strings.Contains(contentStr, "|") && !strings.Contains(contentStr, ",") {
		return VendorDrMaster
	}

	// XML 格式檢查
	if strings.Contains(contentStr, "<?xml") || strings.Contains(contentStr, "<RECS>") {
		// 檢查是否有廠商特有欄位 (使用更嚴格的標籤閉合檢查)
		// d23=手機, d24=緊急聯絡人 為看診大師特有
		if strings.Contains(contentStr, "<d23>") || strings.Contains(contentStr, "<d23/>") ||
			strings.Contains(contentStr, "<d24>") || strings.Contains(contentStr, "<d24/>") {
			return VendorDrMaster
		}
		// d22=地址 為展望特有
		if strings.Contains(contentStr, "<d22>") || strings.Contains(contentStr, "<d22/>") {
			return VendorVision
		}
		// 預設使用健保署標準格式
		return VendorNHI
	}

	// CSV 格式 - 嘗試解析 Header
	if strings.Contains(contentStr, ",") {
		// 檢查是否為健保申報格式 (T/D/P 記錄類型)
		lines := strings.Split(contentStr, "\n")
		if len(lines) > 0 {
			firstLine := strings.TrimSpace(lines[0])

			// 健保申報格式特徵: T 開頭
			if len(firstLine) > 0 && strings.ToUpper(string(firstLine[0])) == "T" {
				// 進一步檢查: 展望通常第二欄是案件分類，耀聖可能是其他
				// 但這裡先回傳 NHI，由後續 Try-Parse 機制優化
				return VendorNHI
			}

			// 檢查標題行關鍵字
			lowerHeader := strings.ToLower(firstLine)
			if strings.Contains(lowerHeader, "yaosheng") || strings.Contains(firstLine, "耀聖") {
				return VendorYaosheng
			}
			if strings.Contains(lowerHeader, "vision") || strings.Contains(firstLine, "展望") {
				return VendorVision
			}
			if strings.Contains(lowerHeader, "drmaster") || strings.Contains(firstLine, "看診大師") {
				return VendorDrMaster
			}
		}
	}

	// 預設使用通用解析器
	return VendorGeneric
}

// ParseHISFileAuto 自動偵測廠商並解析 (含 Try-Parse 機制)
func ParseHISFileAuto(r io.Reader, filename string) (*HISImportResult, error) {
	content, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("讀取檔案失敗: %w", err)
	}

	// 1. 初步偵測
	detectedVendor := detectVendor(content, filename)

	// Generic 本身就是最後手段，不用試跑
	if detectedVendor == VendorGeneric || detectedVendor == VendorAuto {
		return ParseHISFileByVendor(strings.NewReader(string(content)), filename, VendorGeneric)
	}

	// 2. Try-Parse：先用偵測到的廠商解析。
	//    只要有匯入資料就採用，即使部分資料列失敗（失敗明細留在 result 裡回報），
	//    不能因為幾列有問題就丟掉整份廠商格式的解析結果。
	result, err := ParseHISFileByVendor(strings.NewReader(string(content)), filename, detectedVendor)
	if err == nil && result != nil && result.Imported > 0 {
		return result, nil
	}

	// 3. 完全沒有匯入資料：可能是特徵不明顯的其他格式，改用 Generic 再試一次
	fallback, fallbackErr := ParseHISFileByVendor(strings.NewReader(string(content)), filename, VendorGeneric)
	if fallbackErr == nil && fallback != nil && fallback.Imported > 0 {
		return fallback, nil
	}

	// 4. Generic 也救不回來：回報原廠商解析器的結果與錯誤，
	//    它的錯誤訊息比通用 CSV 解析器的更貼近實際問題。
	if err != nil || result != nil {
		return result, err
	}
	return fallback, fallbackErr
}

// GetVendorName 取得廠商中文名稱
func GetVendorName(vendor HISVendor) string {
	switch vendor {
	case VendorYaosheng:
		return "耀聖"
	case VendorVision:
		return "展望"
	case VendorDrMaster:
		return "看診大師"
	case VendorNHI:
		return "健保署標準"
	case VendorGeneric:
		return "通用格式"
	case VendorAuto:
		return "自動偵測"
	default:
		return string(vendor)
	}
}
