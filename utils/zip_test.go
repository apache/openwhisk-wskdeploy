//go:build unit
// +build unit

/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package utils

import (
	"archive/zip"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestZipWriterPreservesIncludedFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix file permissions are not supported on Windows")
	}
	for _, include := range []string{"tls/client.key", "tls"} {
		for _, mode := range []os.FileMode{0600, 0640, 0755} {
			t.Run(fmt.Sprintf("%s/%04o", include, mode), func(t *testing.T) {
				testZipWriterPreservesIncludedFilePermissions(t, include, mode)
			})
		}
	}
}

func testZipWriterPreservesIncludedFilePermissions(t *testing.T, include string, mode os.FileMode) {
	root := t.TempDir()
	functionDir := filepath.Join(root, "function")
	manifestDir := filepath.Join(root, "manifest")
	includeDir := filepath.Join(manifestDir, "tls")
	if err := os.MkdirAll(functionDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(includeDir, 0755); err != nil {
		t.Fatal(err)
	}

	includePath := filepath.Join(includeDir, "client.key")
	content := []byte("included file contents")
	if err := ioutil.WriteFile(includePath, content, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(includePath, mode); err != nil {
		t.Fatal(err)
	}

	archivePath := filepath.Join(root, "action.zip")
	writer := NewZipWriter(functionDir, archivePath, [][]string{{include}}, nil, manifestDir)
	if err := writer.Zip(); err != nil {
		t.Fatal(err)
	}

	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()

	for _, file := range archive.File {
		if file.Name == "tls/client.key" {
			if got := file.Mode().Perm(); got != mode {
				t.Fatalf("included file permissions = %04o, want %04o", got, mode)
			}
			if file.Method != zip.Deflate {
				t.Fatalf("compression method = %d, want Deflate", file.Method)
			}
			reader, err := file.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer reader.Close()
			data, err := ioutil.ReadAll(reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != string(content) {
				t.Fatalf("included file contents = %q, want %q", data, content)
			}
			return
		}
	}
	t.Fatal("included file is missing from archive")
}
