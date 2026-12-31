package govpkwriter_test

import (
	"log"
	"os"
	"testing"

	govpkwriter "github.com/baldurstod/go-vpk-writer"
)

func TestVpk(t *testing.T) {
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	vpk := govpkwriter.NewVpk()

	vpk.SetFile("path/to/file/filename1.ext", []byte("<Content for path/to/file/filename1.ext>"))
	vpk.SetFile("path/to/file/filename2.ext", []byte("<Content for path/to/file/filename2.ext>"))
	vpk.SetFile("path/to/file/filename3.ext", []byte("<Content for path/to/file/filename3.ext>"))
	vpk.SetFile("longerpath/to/file/filename1.ext", []byte("<Content for longerpath/to/file/filename1.ext>"))
	vpk.SetFile("longerpath/to/file/filename2.ext", []byte("<Content for longerpath/to/file/filename2.ext>"))
	vpk.SetFile("longerpath/to/file/filename3.ext", []byte("<Content for longerpath/to/file/filename3.ext>"))
	vpk.SetFile("path/to/file/filename1.anotherext", []byte("<Content for path/to/file/filename1.anotherext>"))
	vpk.SetFile("path/to/file/filename2.anotherext", []byte("<Content for path/to/file/filename2.anotherext>"))
	vpk.SetFile("path/to/file/filename3.anotherext", []byte("<Content for path/to/file/filename3.anotherext>"))
	vpk.SetFile("longerpath/to/file/filename1.anotherext", []byte("<Content for longerpath/to/file/filename1.anotherext>"))
	vpk.SetFile("longerpath/to/file/filename2.anotherext", []byte("<Content for longerpath/to/file/filename2.anotherext>"))
	vpk.SetFile("longerpath/to/file/filename3.anotherext", []byte("<Content for longerpath/to/file/filename3.anotherext>"))

	buf, err := vpk.ToBytes()
	if err != nil {
		t.Error(err)
		return
	}

	err = os.WriteFile("var/test.vpk", buf, 0666)
	if err != nil {
		t.Error(err)
		return
	}
}
