package auth

import (
	"strings"
	"testing"
)

// TestHashPassword_ProducesEncodedHash 验证哈希格式
func TestHashPassword_ProducesEncodedHash(t *testing.T) {
	const password = "correct horse battery staple"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() returned error: %v", err)
	}

	if hash == "" {
		t.Fatal("HashPassword() returned empty hash")
	}
	if hash == password {
		t.Fatal("HashPassword() returned the plaintext password")
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Errorf("hash = %q, want prefix $argon2id$", hash)
	}
	if n := strings.Count(hash, "$"); n != 5 {
		t.Errorf("hash has %d '$', want 5 (格式应为 $argon2id$v=..$m=..$salt$hash)", n)
	}
}

// TestHashPassword_UsesRandomSalt 同一密码两次哈希必须不同
func TestHashPassword_UsesRandomSalt(t *testing.T) {
	const password = "same password"

	h1, err := HashPassword(password)
	if err != nil {
		t.Fatalf("first HashPassword() error: %v", err)
	}
	h2, err := HashPassword(password)
	if err != nil {
		t.Fatalf("second HashPassword() error: %v", err)
	}

	if h1 == h2 {
		t.Error("两次哈希相同，说明没有使用随机盐")
	}
}

// TestHashPassword_EmptyPassword 空密码也应该能哈希
func TestHashPassword_EmptyPassword(t *testing.T) {
	hash, err := HashPassword("")
	if err != nil {
		t.Fatalf("HashPassword(\"\") error: %v", err)
	}
	if hash == "" {
		t.Fatal("空密码的哈希不应为空")
	}
}

// TestCheckPasswordHash 表格驱动测试
func TestCheckPasswordHash(t *testing.T) {
	const password = "s3cr3t-p4ssword"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("setup HashPassword() error: %v", err)
	}
	emptyHash, err := HashPassword("")
	if err != nil {
		t.Fatalf("setup HashPassword(\"\") error: %v", err)
	}

	tests := []struct {
		name      string
		password  string
		hash      string
		wantMatch bool
		wantErr   bool
	}{
		{
			name:      "正确密码",
			password:  password,
			hash:      hash,
			wantMatch: true,
		},
		{
			name:      "错误密码",
			password:  "wrong-password",
			hash:      hash,
			wantMatch: false,
		},
		{
			name:      "大小写不同",
			password:  strings.ToUpper(password),
			hash:      hash,
			wantMatch: false,
		},
		{
			name:      "空密码匹配空密码的哈希",
			password:  "",
			hash:      emptyHash,
			wantMatch: true,
		},
		{
			name:      "用空密码校验非空哈希",
			password:  "",
			hash:      hash,
			wantMatch: false,
		},
		{
			name:     "哈希格式非法",
			password: password,
			hash:     "not-a-valid-hash",
			wantErr:  true,
		},
		{
			name:     "空哈希",
			password: password,
			hash:     "",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, err := CheckPasswordHash(tt.password, tt.hash)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("想要 error，实际拿到 nil（match=%v）", match)
				}
				return
			}
			if err != nil {
				t.Fatalf("不想要 error，实际拿到: %v", err)
			}
			if match != tt.wantMatch {
				t.Errorf("CheckPasswordHash() = %v, want %v", match, tt.wantMatch)
			}
		})
	}
}

// TestCheckPasswordHash_RoundTrip 多轮往返
func TestCheckPasswordHash_RoundTrip(t *testing.T) {
	passwords := []string{
		"a",
		"hello world",
		"中文密码也可以",
		"emoji: 🔐🔑",
		strings.Repeat("x", 200),
	}

	for _, pw := range passwords {
		t.Run(pw, func(t *testing.T) {
			hash, err := HashPassword(pw)
			if err != nil {
				t.Fatalf("HashPassword() error: %v", err)
			}
			match, err := CheckPasswordHash(pw, hash)
			if err != nil {
				t.Fatalf("CheckPasswordHash() error: %v", err)
			}
			if !match {
				t.Error("同一密码校验失败")
			}
		})
	}
}
