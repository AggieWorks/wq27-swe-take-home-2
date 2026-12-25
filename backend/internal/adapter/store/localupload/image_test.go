package localupload

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"testing"
)

func TestStoreImage(t *testing.T) {
	dir := t.TempDir()
	owner := "823e4567-e89b-12d3-a456-426614174000"
	name := "be21d1ae-94e3-4ea4-95f7-984f31cfa34a"
	key := owner + "/" + name
	var data bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if err := png.Encode(&data, img); err != nil {
		t.Fatal(err)
	}
	check := func(k string, b []byte, want int) {
		t.Helper()
		if got := StoreImage(dir, owner, k, bytes.NewReader(b)); got != want {
			t.Fatalf("%q: got %d want %d", k, got, want)
		}
	}
	for _, k := range []string{name + "/" + owner, owner + "/../file", key + "/extra", owner + "/file.png"} {
		check(k, data.Bytes(), 403)
	}
	check(key, data.Bytes()[:12], 415)
	check(key, make([]byte, (5<<20)+1), 413)
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("rejected upload wrote files")
	}
	check(key, data.Bytes(), 200)
	check(key, data.Bytes(), 409)
	got, err := os.ReadFile(dir + "/" + key)
	if err != nil || !bytes.Equal(got, data.Bytes()) {
		t.Fatal("image mismatch")
	}
	data.Reset()
	if err := jpeg.Encode(&data, img, nil); err != nil {
		t.Fatal(err)
	}
	check(owner+"/"+owner, data.Bytes(), 200)
}
