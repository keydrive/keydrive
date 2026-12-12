package service

import (
	"fmt"
	"keydrive/internal/model"
	"testing"
)

var categoryTests = []struct {
	name             string
	mimeType         string
	isDir            bool
	expectedCategory model.Category
	expectedMimeType string
}{
	{"anything.pdf", "", false, model.CategoryDocument, "application/pdf"},
	{"anything.pdf", "", true, model.CategoryFolder, ""},
	{"arbirary_without_ext", "text/arbitrary", false, model.CategoryDocument, "text/arbitrary"},
	{"error.log", "", false, model.CategoryDocument, "text/plain"},
	{"unknown", "", false, model.CategoryBinary, ""},
	{"uppercase.JPG", "", false, model.CategoryImage, "image/jpeg"},
	{"excel_template.xltx", "", false, model.CategoryDocument, "application/vnd.openxmlformats-officedocument.spreadsheetml.template"},
	// Dotted mime types without any matching prefix must not panic.
	{"file.bin", "application/vnd.unknown.thing", false, model.CategoryBinary, "application/vnd.unknown.thing"},
	{"file.bin", "application/x.unknown", false, model.CategoryBinary, "application/x.unknown"},
}

func TestGetFileCategory(t *testing.T) {
	for _, test := range categoryTests {
		t.Run(fmt.Sprintf("%s/%s/%v", test.name, test.mimeType, test.isDir), func(t *testing.T) {
			cat, mime := GetFileCategory(test.name, test.mimeType, test.isDir)
			if cat != test.expectedCategory {
				t.Errorf("Expected category [%s] but got [%s]", test.expectedCategory, cat)
			}
			if mime != test.expectedMimeType {
				t.Errorf("Expected mime type [%s] but got [%s]", test.expectedMimeType, mime)
			}
		})
	}
}
