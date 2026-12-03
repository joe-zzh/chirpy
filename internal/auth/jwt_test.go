package auth

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testSecret = "test-secret-0123456789abcdef0123456789"

// TestMakeJWT_RoundTrip 签发 → 校验，应拿回同一个 userID
func TestMakeJWT_RoundTrip(t *testing.T) {
	userID := uuid.MustParse("3a749f94-46ed-4fab-b7cc-924b7e766d2e")

	token, err := MakeJWT(userID, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() error: %v", err)
	}

	// JWT 必须是三段
	if n := len(strings.Split(token, ".")); n != 3 {
		t.Fatalf("token 有 %d 段，want 3", n)
	}

	got, err := ValidateJWT(token, testSecret)
	if err != nil {
		t.Fatalf("ValidateJWT() error: %v", err)
	}
	if got != userID {
		t.Errorf("userID = %v, want %v", got, userID)
	}
}

// TestMakeJWT_DifferentUsersProduceDifferentTokens
func TestMakeJWT_DifferentUsersProduceDifferentTokens(t *testing.T) {
	u1 := uuid.New()
	u2 := uuid.New()

	t1, err := MakeJWT(u1, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT(u1) error: %v", err)
	}
	t2, err := MakeJWT(u2, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT(u2) error: %v", err)
	}

	if t1 == t2 {
		t.Error("不同用户的 token 不应该相同")
	}
}

// TestMakeJWT_EmptySecret 空密钥不应 panic（但生产环境要禁止）
func TestMakeJWT_EmptySecret(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "", time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() with empty secret error: %v", err)
	}
	if _, err := ValidateJWT(token, ""); err != nil {
		t.Errorf("ValidateJWT() with empty secret error: %v", err)
	}
}

// TestValidateJWT_Errors 各种非法 token
func TestValidateJWT_Errors(t *testing.T) {
	userID := uuid.New()

	validToken, err := MakeJWT(userID, testSecret, time.Hour)
	if err != nil {
		t.Fatalf("setup MakeJWT() error: %v", err)
	}

	expiredToken, err := MakeJWT(userID, testSecret, -time.Minute)
	if err != nil {
		t.Fatalf("setup expired MakeJWT() error: %v", err)
	}

	otherSecretToken, err := MakeJWT(userID, "another-secret-xxxxxxxxxxxxxxxxxxxx", time.Hour)
	if err != nil {
		t.Fatalf("setup other-secret MakeJWT() error: %v", err)
	}

	// 篡改签名（最后两个字符改掉）
	tampered := validToken[:len(validToken)-2] + "xx"

	tests := []struct {
		name      string
		token     string
		secret    string
		wantErrIs error
	}{
		{
			name:      "已过期",
			token:     expiredToken,
			secret:    testSecret,
			wantErrIs: jwt.ErrTokenExpired,
		},
		{
			name:   "密钥不匹配",
			token:  otherSecretToken,
			secret: testSecret,
		},
		{
			name:   "签名被篡改",
			token:  tampered,
			secret: testSecret,
		},
		{
			name:   "格式非法",
			token:  "this.is.not-a-jwt",
			secret: testSecret,
		},
		{
			name:   "空字符串",
			token:  "",
			secret: testSecret,
		},
		{
			name:   "只有两段",
			token:  "aaa.bbb",
			secret: testSecret,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ValidateJWT(tt.token, tt.secret)
			if err == nil {
				t.Fatalf("想要 error，实际成功返回 %v", got)
			}
			if got != uuid.Nil {
				t.Errorf("出错时应返回 uuid.Nil，实际 %v", got)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("error = %v, want errors.Is(_, %v)", err, tt.wantErrIs)
			}
		})
	}
}

// TestValidateJWT_ValidTokenStillPasses 确保上面的错误用例没有过度严格
func TestValidateJWT_ValidTokenStillPasses(t *testing.T) {
	userID := uuid.New()
	token, _ := MakeJWT(userID, testSecret, time.Hour)

	got, err := ValidateJWT(token, testSecret)
	if err != nil {
		t.Fatalf("合法 token 校验失败: %v", err)
	}
	if got != userID {
		t.Errorf("userID = %v, want %v", got, userID)
	}
}
