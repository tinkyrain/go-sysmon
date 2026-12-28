package disk

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tinkyrain/go-sysmon/v2/internal/procfs"
	"github.com/tinkyrain/go-sysmon/v2/internal/statfs"
)

func mountsFiles() map[string]string {
	return map[string]string{
		mountFile: `tmpfs /run tmpfs rw,nosuid,nodev,noexec,relatime,size=1300344k,mode=755,inode64 0 0
/dev/nvme0n1p1 /boot/efi vfat rw,relatime,fmask=0022,dmask=0022,codepage=437,iocharset=iso8859-1,shortname=mixed,errors=remount-ro 0 0
/dev/nvme0n1p5 / ext4 rw,relatime 0 0
`,
	}
}

func TestReadMountsSuccess(t *testing.T) {
	t.Parallel()

	expected := []Mount{
		{
			Path:      "/boot/efi",
			Total:     120,
			Available: 50,
		},
		{
			Path:      "/",
			Total:     120,
			Available: 50,
		},
	}

	reader := mountsReader{
		fs: procfs.New(tempDirWithFiles(t, mountsFiles())),
		statfsFunc: func(string) (statfs.Stats, error) {
			result := statfs.Stats{}
			result.BlockSize = 10
			result.Blocks = 12
			result.Available = 5
			return result, nil
		},
	}

	result, err := reader.read()

	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestReadMountsError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name               string
		fileContent        string
		statfsFunc         statfs.Func
		expectedError      error
		expectedReadResult []Mount
	}{
		{
			name:               "an empty mounts file is an error",
			fileContent:        "",
			statfsFunc:         func(string) (statfs.Stats, error) { return statfs.Stats{}, nil },
			expectedError:      ErrEmptyMountsData,
			expectedReadResult: nil,
		},
		{
			name:               "a file with no supported filesystem is an error",
			fileContent:        "/dev/nvme0n1p1 /boot/efi vfat123 rw,relatime,fmask=0022,dmask=0022",
			statfsFunc:         func(string) (statfs.Stats, error) { return statfs.Stats{}, nil },
			expectedError:      ErrNoSuitableMountsData,
			expectedReadResult: nil,
		},
		{
			name:               "a statfs failure is passed through",
			fileContent:        "/dev/nvme0n1p5 / ext4 rw,relatime 0 0",
			statfsFunc:         func(string) (statfs.Stats, error) { return statfs.Stats{}, fs.ErrNotExist },
			expectedError:      fs.ErrNotExist,
			expectedReadResult: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := mountsFiles()
			files[mountFile] = tc.fileContent

			reader := mountsReader{
				fs:         procfs.New(tempDirWithFiles(t, files)),
				statfsFunc: tc.statfsFunc,
			}

			result, err := reader.read()

			require.ErrorIs(t, err, tc.expectedError)
			assert.Equal(t, tc.expectedReadResult, result)
		})
	}
}
