package browseruse

import (
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func TestParseActionAcceptsOnlyBrowserDecisions(t *testing.T) {
	click, err := parseAction("```json\n{\"kind\":\"click\",\"target\":3}\n```")
	if err != nil || click.Kind != "click" || click.Target != 3 {
		t.Fatalf("click = %+v, %v", click, err)
	}
	prose, err := parseAction("Tôi sẽ nhập từ khóa vào ô tìm kiếm:\n```json\n{\"kind\":\"fill\",\"target\":1,\"text\":\"wails v3\"}\n```")
	if err != nil || prose.Kind != "fill" || prose.Target != 1 || prose.Text != "wails v3" {
		t.Fatalf("prose = %+v, %v", prose, err)
	}
	upload, err := parseAction(`{"kind":"upload","target":2,"text":"C:\\Users\\test\\Downloads\\doraemon.png"}`)
	if err != nil || upload.Kind != "upload" || upload.Target != 2 {
		t.Fatalf("upload = %+v, %v", upload, err)
	}
	for _, invalid := range []string{
		`{"kind":"evaluate","text":"document.cookie"}`,
		`{"kind":"click","target":0}`,
		`{"kind":"wait","seconds":900}`,
		`{"kind":"scroll","pixels":3000}`,
		`{"kind":"done","text":""}`,
		`{"kind":"upload","target":1,"text":""}`,
		`{"kind":"click","target":4} {"kind":"click","target":5}`,
	} {
		if _, err := parseAction(invalid); !errors.Is(err, errInvalidAction) {
			t.Errorf("accepted invalid action %s: %v", invalid, err)
		}
	}
}

func TestNativeFrameUsesUTF8ByteLength(t *testing.T) {
	data := []byte(`{"type":"start","prompt":"Tạo ảnh"}`)
	var pipe bytes.Buffer
	if err := binary.Write(&pipe, binary.LittleEndian, uint32(len(data))); err != nil {
		t.Fatal(err)
	}
	pipe.Write(data)
	message, err := readRequest(&pipe)
	if err != nil || message.Type != "start" || message.Prompt != "Tạo ảnh" {
		t.Fatalf("frame = %+v, %v", message, err)
	}
	if err := binary.Write(&pipe, binary.LittleEndian, uint32(maxFrame+1)); err != nil {
		t.Fatal(err)
	}
	if _, err := readRequest(&pipe); err == nil {
		t.Fatal("accepted an oversized frame")
	}
}
