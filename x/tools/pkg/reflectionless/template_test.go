package reflectionless

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderSource(t *testing.T) {
	got, e := renderSource([]byte("body"), Options{}, "p", nil)
	if e != nil || string(got) != "body" {
		t.Fatalf("%q %v", got, e)
	}
	p := filepath.Join(t.TempDir(), "tmpl")
	_ = os.WriteFile(p, []byte("{{.Package}}:{{.Target}}:{{.Source}}"), 0600)
	got, e = renderSource([]byte("src"), Options{TemplatePath: p, Target: "streams"}, "p", nil)
	if e != nil || string(got) != "p:streams:src" {
		t.Fatalf("%q %v", got, e)
	}
	if _, e = renderSource(nil, Options{TemplatePath: p + "missing"}, "", nil); e == nil {
		t.Fatal("parse error")
	}
	bad := filepath.Join(t.TempDir(), "bad")
	_ = os.WriteFile(bad, []byte("{{.Missing}}"), 0600)
	if _, e = renderSource(nil, Options{TemplatePath: bad}, "", nil); e == nil {
		t.Fatal("execute error")
	}
}

func TestGeneratedTemplateWriterRetainsFirstError(t *testing.T) {
	var output bytes.Buffer
	writer := &generatedTemplateWriter{dst: &output}
	writer.Execute("missing-template", generatedTemplateData{})
	firstErr := writer.Err()
	if firstErr == nil {
		t.Fatal("expected template error")
	}

	writer.Execute("unmarshalMethodEnd", generatedTemplateData{})
	if err := writer.Err(); err == nil || err.Error() != firstErr.Error() {
		t.Fatalf("template error changed: first=%v later=%v", firstErr, err)
	}
	if output.Len() != 0 {
		t.Fatalf("unexpected output after template failure: %q", output.String())
	}
}
