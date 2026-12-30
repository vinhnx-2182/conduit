package presenter

import "github.com/vinhnx-2182/conduit/internal/models"

// ProfileDTO là phần công khai của user, không có email và password.
type ProfileDTO struct {
	Username  string  `json:"username"`
	Bio       *string `json:"bio"`
	Image     *string `json:"image"`
	Following bool    `json:"following"` // luôn false tới Bài 6
}

func profile(u models.User) ProfileDTO {
	return ProfileDTO{Username: u.Username, Bio: nullable(u.Bio), Image: nullable(u.Image)}
}

// nullable trả nil cho chuỗi rỗng, vì bộ test RealWorld yêu cầu bio và image chưa có là null.
func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type SingleProfile struct {
	Profile ProfileDTO `json:"profile"`
}

func Profile(u models.User) SingleProfile {
	return SingleProfile{Profile: profile(u)}
}
