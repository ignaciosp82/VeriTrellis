package project

import (
	"archive/tar"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Report files are written by the project's own tool into a directory that vt
// creates for each execution. Commands refer to it with the {report_dir}
// placeholder or the environment variable of the format.
const reportPlaceholder = "{report_dir}"

// reportKind describes a result format whose command writes report files.
type reportKind struct {
	label, extension, variable, dockerDir string
	limit, files                          int
}

var reportKinds = map[string]reportKind{
	"junit-xml":    {"JUnit XML", ".xml", junitReportVariable, junitDockerReportDir, junitReportLimit, junitReportFiles},
	mutationFormat: {"mutation JSON", ".json", mutationReportVariable, mutationDockerReportDir, mutationReportLimit, 1},
}

// dockerBootstrap sends the command's own output to stderr and then streams
// the report directory to stdout as a tar archive.
func (kind reportKind) dockerBootstrap() string {
	return `tar -xf - -C /work || exit 124; mkdir -p ` + kind.dockerDir +
		` || exit 124; "$@" >&2; code=$?; tar -cf - -C ` + kind.dockerDir + ` . || exit 124; exit $code`
}

func reportCommand(command []string, reportDir string) []string {
	resolved := make([]string, len(command))
	for i, arg := range command {
		resolved[i] = strings.ReplaceAll(arg, reportPlaceholder, reportDir)
	}
	return resolved
}

type reportFile struct {
	name string
	data []byte
}

// reportReader collects report files within the limits of their kind.
type reportReader struct {
	kind    reportKind
	total   int
	reports []reportFile
}

func (reader *reportReader) selects(name string) bool {
	return strings.EqualFold(path.Ext(name), reader.kind.extension)
}

func (reader *reportReader) add(name string, regular bool, content io.Reader) error {
	if !regular {
		return fmt.Errorf("%s reports must be regular files", reader.kind.label)
	}
	if len(reader.reports) == reader.kind.files {
		return fmt.Errorf("too many %s reports", reader.kind.label)
	}
	data, err := io.ReadAll(io.LimitReader(content, int64(reader.kind.limit+1-reader.total)))
	if err != nil {
		return err
	}
	reader.total += len(data)
	if reader.total > reader.kind.limit {
		return fmt.Errorf("%s reports exceed %d MiB", reader.kind.label, reader.kind.limit>>20)
	}
	reader.reports = append(reader.reports, reportFile{name, data})
	return nil
}

// readDirectory collects the top-level report files written by a local run.
func (kind reportKind) readDirectory(dir string) ([]reportFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	reader := reportReader{kind: kind}
	for _, entry := range entries {
		if !reader.selects(entry.Name()) {
			continue
		}
		if err := reader.addPath(filepath.Join(dir, entry.Name())); err != nil {
			return nil, err
		}
	}
	return reader.reports, nil
}

func (reader *reportReader) addPath(name string) error {
	info, err := os.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return reader.add(filepath.Base(name), false, nil)
	}
	file, err := os.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()
	return reader.add(filepath.Base(name), true, file)
}

// readArchive collects the top-level report files from the tar stream that the
// Docker bootstrap writes to stdout.
func (kind reportKind) readArchive(data []byte) ([]reportFile, error) {
	archive := tar.NewReader(bytes.NewReader(data))
	reader := reportReader{kind: kind}
	for {
		header, err := archive.Next()
		if errors.Is(err, io.EOF) {
			return reader.reports, nil
		}
		if err != nil {
			return nil, err
		}
		name := path.Clean(strings.TrimPrefix(header.Name, "./"))
		if name == "." || strings.Contains(name, "/") || !reader.selects(name) {
			continue
		}
		if err := reader.add(name, header.Typeflag == tar.TypeReg, archive); err != nil {
			return nil, err
		}
	}
}
