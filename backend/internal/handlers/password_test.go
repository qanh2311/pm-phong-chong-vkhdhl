package handlers

import (
	"strings"
	"testing"
)

func TestPasswordHelpers(t *testing.T) {
	password := "MatkhauTest123!"

	// 1. Hash mật khẩu
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal("HashPassword thất bại:", err)
	}

	// 2. Không được lưu mật khẩu gốc
	if hash == password {
		t.Error("Hash không được giống mật khẩu gốc")
	}

	// 3. Mật khẩu đúng
	if !CheckPassword(password, hash) {
		t.Error("Không xác minh được mật khẩu đúng")
	}

	// 4. Mật khẩu sai
	if CheckPassword("SaiMatKhau123!", hash) {
		t.Error("Chấp nhận mật khẩu sai")
	}

	// 5. Hash không hợp lệ
	if CheckPassword(password, "invalid_hash") {
		t.Error("Chấp nhận hash khoogn hợp lệ")
	}

	// 6. Mật khẩu trống
	if _, err := HashPassword(""); err == nil {
		t.Error("Phải từ chối mật khẩu trống")
	}

	// 7. Mật khẩu vượt quá 72 byte
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Error("Phải từ chối mật khẩu quá dài")
	}

}
