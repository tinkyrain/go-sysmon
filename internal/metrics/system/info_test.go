package system

import (
	"os"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tinkyrain/go-sysmon/v2/internal/procfs"
)

func infoFiles() map[string]string {
	return map[string]string{
		hostnameFile:  "hostname",
		osreleaseFile: "osrelease",
		ostypeFile:    "ostype",
	}
}

func TestReadInfoSuccess(t *testing.T) {
	t.Parallel()

	files := infoFiles()
	expected := Info{
		Hostname: files[hostnameFile],
		OS:       files[ostypeFile],
		Kernel:   files[osreleaseFile],
		Arch:     runtime.GOARCH,
	}

	reader := infoReader{fs: procfs.New(tempDirWithFiles(t, files))}

	result, err := reader.read()

	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestReadInfoScanError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		targetFile string
	}{
		{
			name:       "a missing hostname file is an error",
			targetFile: hostnameFile,
		},
		{
			name:       "a missing osrelease file is an error",
			targetFile: osreleaseFile,
		},
		{
			name:       "a missing ostype file is an error",
			targetFile: ostypeFile,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := infoFiles()
			delete(files, tc.targetFile)

			reader := infoReader{fs: procfs.New(tempDirWithFiles(t, files))}
			result, err := reader.read()

			require.ErrorIs(t, err, os.ErrNotExist)
			assert.Equal(t, Info{}, result)
		})
	}
}

func TestReadInfoFileIsEmptyError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name       string
		targetFile string
	}{
		{
			name:       "an empty hostname file is an error",
			targetFile: hostnameFile,
		},
		{
			name:       "an empty osrelease file is an error",
			targetFile: osreleaseFile,
		},
		{
			name:       "an empty ostype file is an error",
			targetFile: ostypeFile,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := infoFiles()
			files[tc.targetFile] = ""

			reader := infoReader{fs: procfs.New(tempDirWithFiles(t, files))}
			result, err := reader.read()

			require.ErrorIs(t, err, ErrEmptyInfoData)
			assert.Equal(t, Info{}, result)
		})
	}
}
