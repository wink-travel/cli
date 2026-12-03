// Package form builds the multipart body of an upload. Every file is checked before any part is
// written, so a bad file means nothing is built, and nothing is sent. A message names a file as it was
// typed and never quotes what is in it.
package form

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"

	"github.com/wink-travel/cli/internal/clierr"
)

// MaxBody is the most that the files of a body may hold, to keep what wink holds in memory in bounds. The platform
// has limits of its own, and its refusal is shown as it is.
const MaxBody int64 = 64 << 20

// Part is one part of a form: a text part has a Value, a file part a Path.
type Part struct {
	Name, Value, Path string
	File              bool
}

// Summary says what a part is, without its content or the directory of its file.
type Summary struct {
	Name     string `json:"name"`
	FileName string `json:"filename,omitempty"`
	Type     string `json:"type,omitempty"`
	Size     int64  `json:"size"`
}

// Built is a form ready to send.
type Built struct {
	Body        []byte
	ContentType string
	Summary     []Summary
}

// Build makes the body of a form from its parts, in order. The files may hold at most "most" bytes in
// all; text parts and the framing of the form are not counted.
func Build(parts []Part, most int64) (Built, error) {
	return build(parts, most, func() {})
}

// build is Build with something to run between the check of the files and the reading of them. Only a
// test gives it work, to change a file in that gap.
func build(parts []Part, most int64, afterCheck func()) (Built, error) {
	if err := checkNames(parts); err != nil {
		return Built{}, err
	}
	if err := checkFiles(parts, most); err != nil {
		return Built{}, err
	}
	afterCheck()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	var summary []Summary
	remaining := most
	for _, p := range parts {
		if !p.File {
			if err := writeText(writer, p); err != nil {
				return Built{}, err
			}
			summary = append(summary, Summary{Name: p.Name, Size: int64(len(p.Value))})
			continue
		}
		s, err := writeFile(writer, p, remaining)
		if err != nil {
			return Built{}, err
		}
		remaining -= s.Size
		summary = append(summary, s)
	}
	if err := writer.Close(); err != nil {
		return Built{}, clierr.Usagef("the form cannot be written")
	}
	return Built{Body: body.Bytes(), ContentType: writer.FormDataContentType(), Summary: summary}, nil
}

// checkNames refuses a part name that could write another header line into its part.
func checkNames(parts []Part) error {
	for _, p := range parts {
		if strings.ContainsFunc(p.Name, unicode.IsControl) {
			return clierr.Usagef("the name of a part holds a control character")
		}
	}
	return nil
}

// checkFiles looks at every file before any is read.
func checkFiles(parts []Part, most int64) error {
	var total int64
	for _, p := range parts {
		if !p.File {
			continue
		}
		info, err := os.Stat(p.Path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return clierr.Usagef("file %q does not exist", p.Path)
		case err != nil:
			return clierr.Usagef("file %q cannot be read", p.Path)
		case !info.Mode().IsRegular():
			return clierr.Usagef("file %q is not a regular file", p.Path)
		case info.Size() == 0:
			return clierr.Usagef("file %q is empty", p.Path)
		case strings.ContainsFunc(filepath.Base(p.Path), unicode.IsControl):
			return clierr.Usagef("the name of file %q holds a control character", p.Path)
		}
		if total += info.Size(); total > most {
			return tooLarge(p.Path, most)
		}
	}
	return nil
}

func tooLarge(path string, most int64) error {
	return clierr.Usagef("file %q makes the upload too large: at most %d MiB", path, most>>20)
}

var quotes = strings.NewReplacer("\\", "\\\\", `"`, `\"`)

func header(name, fileName, contentType string) textproto.MIMEHeader {
	disposition := fmt.Sprintf(`form-data; name="%s"`, quotes.Replace(name))
	h := textproto.MIMEHeader{}
	if fileName != "" {
		disposition += fmt.Sprintf(`; filename="%s"`, quotes.Replace(fileName))
		h.Set("Content-Type", contentType)
	}
	h.Set("Content-Disposition", disposition)
	return h
}

func writeText(w *multipart.Writer, p Part) error {
	out, err := w.CreatePart(header(p.Name, "", ""))
	if err == nil {
		_, err = io.WriteString(out, p.Value)
	}
	if err != nil {
		return clierr.Usagef("the form cannot be written")
	}
	return nil
}

// writeFile reads a file, at most limit bytes of it, and writes it as a part.
func writeFile(w *multipart.Writer, p Part, limit int64) (Summary, error) {
	// O_NONBLOCK keeps a pipe that replaced the file since the check from blocking the open.
	file, err := os.OpenFile(p.Path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return Summary{}, clierr.Usagef("file %q cannot be read", p.Path)
	}
	defer func() { _ = file.Close() }()
	if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
		return Summary{}, clierr.Usagef("file %q is not a regular file", p.Path)
	}
	// One byte more than the limit shows that the file grew since it was checked.
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	switch {
	case err != nil:
		return Summary{}, clierr.Usagef("file %q cannot be read", p.Path)
	case int64(len(content)) > limit:
		return Summary{}, tooLarge(p.Path, limit)
	case len(content) == 0:
		return Summary{}, clierr.Usagef("file %q is empty", p.Path)
	}
	name := filepath.Base(p.Path)
	kind := typeOf(name, content)
	out, err := w.CreatePart(header(p.Name, name, kind))
	if err == nil {
		_, err = out.Write(content)
	}
	if err != nil {
		return Summary{}, clierr.Usagef("the form cannot be written")
	}
	return Summary{Name: p.Name, FileName: name, Type: kind, Size: int64(len(content))}, nil
}

// knownTypes are the common media files whose type does not depend on the tables of the machine, which
// may have none (a minimal container). They are in lower case.
var knownTypes = map[string]string{
	".mp4": "video/mp4", ".mov": "video/quicktime", ".m4v": "video/x-m4v", ".mkv": "video/x-matroska",
	".avi": "video/x-msvideo", ".webm": "video/webm", ".mp3": "audio/mpeg", ".wav": "audio/wav",
	".tif": "image/tiff", ".tiff": "image/tiff", ".heic": "image/heic", ".heif": "image/heif", ".bmp": "image/bmp",
}

// typeOf is the content type of a file: by its extension, else by what it starts with.
func typeOf(name string, content []byte) string {
	extension := strings.ToLower(filepath.Ext(name))
	if kind, known := knownTypes[extension]; known {
		return kind
	}
	if kind := mime.TypeByExtension(extension); kind != "" {
		return kind
	}
	return http.DetectContentType(content)
}
