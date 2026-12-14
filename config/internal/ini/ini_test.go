package ini

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidDataFiles(t *testing.T) {
	const expectedFileSuffix = "_expected"
	err := filepath.WalkDir(filepath.Join("testdata", "valid"),
		func(path string, d fs.DirEntry, fnErr error) (err error) {
			if strings.HasSuffix(path, expectedFileSuffix) {
				return nil
			}

			if d.IsDir() {
				return nil
			}

			f, err := os.Open(path)
			if err != nil {
				t.Errorf("%s: unexpected error, %v", path, err)
			}

			defer func() {
				closeErr := f.Close()
				if err == nil {
					err = closeErr
				} else if closeErr != nil {
					err = fmt.Errorf("file close error: %v, original error: %w", closeErr, err)
				}
			}()

			v, err := Parse(f, path)
			if err != nil {
				t.Errorf("%s: unexpected parse error, %v", path, err)
			}

			expectedPath := path + "_expected"
			e := map[string]any{}

			b, err := os.ReadFile(expectedPath)
			if err != nil {
				// ignore files that do not have an expected file
				return nil
			}

			err = json.Unmarshal(b, &e)
			if err != nil {
				t.Errorf("unexpected error during deserialization, %v", err)
			}

			for profile, tableIface := range e {
				p, ok := v.GetSection(profile)
				if !ok {
					t.Fatal("could not find profile " + profile)
				}

				table := tableIface.(map[string]any)
				for k, v := range table {
					switch e := v.(type) {
					case string:
						var a string
						if p.values[k].mp != nil {
							a = fmt.Sprintf("%v", p.values[k].mp)
						} else {
							a = p.values[k].str
						}
						if e != a {
							t.Errorf("%s: expected %v, but received %v for profile %v", path, e, a, profile)
						}
					default:
						t.Errorf("unexpected type: %T", e)
					}
				}
			}

			return nil
		})
	if err != nil {
		t.Fatalf("Error while walking the file tree rooted at root, %d", err)
	}
}

func TestOpenFileDirectory(t *testing.T) {
	_, err := OpenFile(t.TempDir())
	if err == nil {
		t.Fatal("expect error opening a directory, got nil")
	}
	var v *UnableToReadFile
	if !errors.As(err, &v) {
		t.Errorf("expect *UnableToReadFile error, got %T: %v", err, err)
	}
}
