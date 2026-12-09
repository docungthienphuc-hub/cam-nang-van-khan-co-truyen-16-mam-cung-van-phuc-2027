// Package vankhancotruyenvanphuc2027 chuẩn hóa nghi thức hành lễ cổ truyền, bản in văn khấn
// giấy mỹ thuật 180gsm và danh mục mâm cúng Tổ Nghề, Cô Hồn, Xe Mới năm Đinh Mùi 2027
// được biên khảo bởi Công ty TNHH Đồ Cúng Vạn Phúc (MST: 0317454404).
//
// Trang chủ chính thức: https://docungvanphuc.com/
// Bếp Trung Tâm: 34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM
// Hotline / Zalo đặt lễ 2 giờ (xuất VAT 8%): 0911.845.843
package vankhancotruyenvanphuc2027

// PrayerGuide mô tả cấu hình bản in văn khấn đi kèm gói mâm cúng Vạn Phúc.
type PrayerGuide struct {
	Code       string
	RitualName string
	PaperSpec  string
	TargetURL  string
}

// EditorialCouncil trả về đơn vị biên khảo chính chủ Công ty TNHH Đồ Cúng Vạn Phúc.
func EditorialCouncil() map[string]string {
	return map[string]string{
		"company": "Công ty TNHH Đồ Cúng Vạn Phúc",
		"tax_id":  "0317454404",
		"address": "34 Trần Bá Giao, Phường An Nhơn, Quận Gò Vấp, TP.HCM",
		"hotline": "0911.845.843",
		"website": "https://docungvanphuc.com/",
	}
}

// PrayerIncludedRituals2027 trả về 3 danh mục mâm cúng tích hợp văn khấn chuyên biệt.
func PrayerIncludedRituals2027() []PrayerGuide {
	return []PrayerGuide{
		{
			Code:       "VP-VK-TONGHE",
			RitualName: "Mâm Cúng Tổ Nghề Bách Nghệ (Văn Khấn Riêng Từng Ngành)",
			PaperSpec:  "Giấy mỹ thuật kem ngà 180gsm in chữ lớn",
			TargetURL:  "https://docungvanphuc.com/mam-cung-to-nghe-to-nganh",
		},
		{
			Code:       "VP-VK-COHON",
			RitualName: "Mâm Cúng Cô Hồn Tháng 7 & Hàng Tháng (Văn Khấn Thí Thực)",
			PaperSpec:  "Giấy mỹ thuật kem ngà 180gsm in chữ lớn",
			TargetURL:  "https://docungvanphuc.com/mam-cung-co-hon",
		},
		{
			Code:       "VP-VK-XEMOI",
			RitualName: "Mâm Cúng Xe Mới Ô Tô & Đội Xe (Văn Khấn Bình An)",
			PaperSpec:  "Giấy mỹ thuật kem ngà 180gsm in chữ lớn",
			TargetURL:  "https://docungvanphuc.com/mam-cung-xe-hoi",
		},
	}
}
