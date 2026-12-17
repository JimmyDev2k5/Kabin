package native

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestWordLive(t *testing.T) {
	if os.Getenv("KABIN_TEST_WORD") != "1" {
		t.Skip()
	}
	p, e := (System{}).Open("1 · Mở Microsoft Word")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	result, e := (System{}).WindowsAction(context.Background(), "word_write", "Sáu giờ sáng, Sài Gòn thức dậy trong mùi cà phê và bánh mì nóng. Dưới tán me, cô bán xôi mở vung nồi, để hơi trắng bay ngang những chiếc ghế nhựa xanh. Một bác tài dựng xe bên lề, gọi ly đen đá ít đường. Từ ban công tầng hai, tôi nghe tiếng chổi tre quét lá xen giữa tiếng rao quen thuộc. Đèn giao thông vừa chuyển màu, dòng xe đã nối nhau qua ngã tư. Tôi thong thả buộc dây giày, bước xuống phố và mua thêm một ổ bánh mì cho mẹ như mọi ngày.")
	if e != nil || !strings.Contains(result, "100 từ") {
		t.Fatal(result, e)
	}
	t.Log(result)
}

func TestAppsLive(t *testing.T) {
	if os.Getenv("KABIN_TEST_APPS") != "1" {
		t.Skip()
	}
	p, err := (System{}).Open("Kabin · Test")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, step := range []struct{ action, value, expect string }{{"calculate", "24*7", "168"}, {"pencil", "", "bút chì"}, {"downloads", "", "downloads"}} {
		p.Update(step.action, false)
		result, e := (System{}).WindowsAction(context.Background(), step.action, step.value)
		t.Log(step.action, result, e)
		if e != nil || !strings.Contains(result, step.expect) {
			t.Errorf("expected %s", step.expect)
		}
	}
}
