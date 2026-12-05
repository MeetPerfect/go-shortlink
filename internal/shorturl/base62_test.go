package shorturl

import "testing"

func TestEncode(t *testing.T) {
	cases := []struct {
		n    uint64
		want string
	}{
		{0, "0"},
		{61, "Z"},
		{62, "10"},
		{3844, "100"}, // 62*62
	}
	for _, c := range cases {
		if got := Encode(c.n); got != c.want {
			t.Errorf("Encode(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestRandomCode(t *testing.T) {
	code, err := RandomCode(6)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 6 {
		t.Fatalf("len = %d, want 6", len(code))
	}
	// 两次生成的码大概率不同，撞上的概率是 62^6 分之一
	code2, _ := RandomCode(6)
	if code == code2 {
		t.Logf("warning: random collision (very unlikely): %q", code)
	}
}
