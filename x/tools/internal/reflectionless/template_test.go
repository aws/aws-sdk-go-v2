package reflectionless

import (
	"bytes"
	"testing"
)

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
