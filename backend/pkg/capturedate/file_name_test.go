package capturedate

import (
	"testing"
	"time"
)

func TestParseFileName(t *testing.T) {
	now := time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	testCases := []struct {
		fileName string
		isValid  bool
		expected time.Time
	}{
		{"IMG-20221126-WA0001.jpg", true, time.Date(2022, 11, 26, 12, 0, 0, 0, time.UTC)},
		{"Screenshot_20221126_211627.jpg", true, time.Date(2022, 11, 26, 21, 16, 27, 0, time.UTC)},
		{"Screenshot_20261003_141704_WhatsApp.jpg", true, time.Date(2026, 10, 3, 14, 17, 4, 0, time.UTC)},
		{"20160327205605_1.jpg", true, time.Date(2016, 3, 27, 20, 56, 5, 0, time.UTC)},
		{"20240212_152054 (1).jpg", true, time.Date(2024, 2, 12, 15, 20, 54, 0, time.UTC)},
		{"20251229_094508~2.jpg", true, time.Date(2025, 12, 29, 9, 45, 8, 0, time.UTC)},
		{"IMG_20250913_192916_382.jpg", true, time.Date(2025, 9, 13, 19, 29, 16, 0, time.UTC)},
		{"Comprovante_20260728T094059295001.png", true, time.Date(2026, 7, 28, 9, 40, 59, 0, time.UTC)},
		{"IMG_2022-09-26 16.42.31.jpg", true, time.Date(2022, 9, 26, 16, 42, 31, 0, time.UTC)},
		{"Captura de tela 2025-06-11 000721.png", true, time.Date(2025, 6, 11, 0, 7, 21, 0, time.UTC)},
		{"WhatsApp Image 2026-01-24 at 21.37.47.jpeg", true, time.Date(2026, 1, 24, 21, 37, 47, 0, time.UTC)},
		{"Screenshot_2022-07-20-10-11-12-123_com.app.jpg", true, time.Date(2022, 7, 20, 10, 11, 12, 0, time.UTC)},
		{"cache_%2Fstorage%2FDCIM%2FCamera%2F20150220_213706.jpg", true, time.Date(2015, 2, 20, 21, 37, 6, 0, time.UTC)},
		{"2022-08-22_92762016.JPG", true, time.Date(2022, 8, 22, 12, 0, 0, 0, time.UTC)},
		{"2022-07-20_706301.JPG", true, time.Date(2022, 7, 20, 12, 0, 0, 0, time.UTC)},
		{"2018-11-28_-2118876156.JPG", true, time.Date(2018, 11, 28, 12, 0, 0, 0, time.UTC)},
		{"99999999_20200101.jpg", true, time.Date(2020, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"10350328_911931998847164_8819086328940665355_n.jpg", false, time.Time{}},
		{"965357002077397052.gif", false, time.Time{}},
		{"IMG-20221326-WA0001.jpg", false, time.Time{}},
		{"IMG-20220231-WA0001.jpg", false, time.Time{}},
		{"boleto 20301212.png", false, time.Time{}},
		{"18991231_101010.jpg", false, time.Time{}},
		{"IMG_0001.JPG", false, time.Time{}},
		{"", false, time.Time{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.fileName, func(t *testing.T) {
			parsedDate, isValid := ParseFileName(testCase.fileName, now)
			if isValid != testCase.isValid || !parsedDate.Equal(testCase.expected) {
				t.Fatalf("ParseFileName = %v, %v; want %v, %v", parsedDate, isValid, testCase.expected, testCase.isValid)
			}
		})
	}
}
