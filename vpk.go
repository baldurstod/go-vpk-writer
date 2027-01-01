package govpkwriter

import (
	"encoding/binary"
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

const VpkSignature = 0x55aa1234
const VpkVersion = 2

// const VPKHeaderV1Size = 12
const VPKHeaderV2Size = 28
const OtherMD5SectionSize = 48
const SignatureSectionSize = 296

const DirectoryArchiveIndex = 0x7fff
const EntryHeaderLength = 18
const EntryTerminator = 0xffff

type Vpk struct {
	files map[string][]byte
}

func NewVpk() *Vpk {
	return &Vpk{
		files: map[string][]byte{},
	}
}

func (vpk *Vpk) SetFile(path string, content []byte) error {
	// Enforce front slashes
	path = strings.ReplaceAll(path, "\\", "/")
	path = filepath.Clean(path)
	vpk.files[path] = content
	return nil
}

func (vpk *Vpk) ToBytes() ([]byte, error) {
	fileDataSectionSize := VPKHeaderV2Size
	for _, b := range vpk.files {
		fileDataSectionSize += len(b)
	}

	tree, err := vpk.getTree()
	if err != nil {
		return nil, err
	}

	treeSize, filesSize := tree.treeSize()

	bufferSize := VPKHeaderV2Size + treeSize + filesSize

	var buf = make([]byte, bufferSize)

	binary.LittleEndian.PutUint32(buf[:], VpkSignature)
	binary.LittleEndian.PutUint32(buf[4:], VpkVersion)
	binary.LittleEndian.PutUint32(buf[8:], uint32(treeSize))
	binary.LittleEndian.PutUint32(buf[12:], uint32(filesSize))

	// TODO: populate ArchiveMD5SectionSize OtherMD5SectionSize SignatureSectionSize
	// We leave them at 0 for now

	tree.write(buf[VPKHeaderV2Size:])

	pointer := VPKHeaderV2Size + treeSize
	for _, arr := range tree.order {
		entry, found := tree.tree[arr[0]][arr[1]][arr[2]]
		if !found {
			return nil, fmt.Errorf("entry for %s is missing", path.Join(arr[1], arr[2])+"."+arr[0])
		}
		copy(buf[pointer:], entry.content)
		pointer += len(entry.content)
	}

	return buf, nil
}

func (vpk *Vpk) getTree() (*VpkTree, error) {
	tree := NewVpkTree()

	for completePath, b := range vpk.files {
		// Extract path, filename and extension
		ext := path.Ext(completePath)
		if ext == "" {
			break
		}
		dir, name := path.Split(completePath)
		// Remove the trailing slash in dir
		dir = filepath.Clean(dir)
		if name == "" {
			break
		}
		name = name[:len(name)-len(ext)]
		ext = ext[1:]

		var err error
		if _, err = tree.addEntry(dir, name, ext, b); err != nil {
			return nil, err
		}
	}

	return tree, nil
}

type VpkFileEntry struct {
	content []byte
	offset  uint32 // Offset relative to the start of file data
}

type VpkTree struct {
	tree map[string]map[string]map[string]*VpkFileEntry
	// Iteration order
	order  [][3]string
	offset uint32
}

func NewVpkTree() *VpkTree {
	return &VpkTree{
		tree:   map[string]map[string]map[string]*VpkFileEntry{},
		order:  make([][3]string, 0, 100),
		offset: 0,
	}
}

func (vpkTree *VpkTree) addEntry(dir string, name string, ext string, content []byte) (*VpkFileEntry, error) {
	var v1 map[string]map[string]*VpkFileEntry
	var v2 map[string]*VpkFileEntry
	var entry *VpkFileEntry
	var found bool
	if v1, found = vpkTree.tree[ext]; !found {
		v1 = map[string]map[string]*VpkFileEntry{}
		vpkTree.tree[ext] = v1
	}

	if v2, found = v1[dir]; !found {
		v2 = map[string]*VpkFileEntry{}
		v1[dir] = v2
	}

	if entry, found = v2[name]; found {
		return nil, fmt.Errorf("entry already exist for path %s %s %s", dir, name, ext)
	}

	entry = &VpkFileEntry{offset: vpkTree.offset, content: content}
	vpkTree.offset += uint32(len(content))
	v2[name] = entry
	vpkTree.order = append(vpkTree.order, [3]string{ext, dir, name})

	return entry, nil
}

func (vpkTree *VpkTree) treeSize() (int, int) {
	bufferSize := 0
	filesSize := 0
	for ext, paths := range vpkTree.tree {
		bufferSize += len(ext) + 1 // Extension + null terminator

		for path, files := range paths {
			bufferSize += len(path) + 1 // Path + null terminator

			for file, entry := range files {
				bufferSize += len(file) + 1     // Filename + null terminator
				bufferSize += EntryHeaderLength // Entry length
				filesSize += int(len(entry.content))
			}
			bufferSize++ // Advance 1 extra byte for files end
		}
		bufferSize++ // Advance 1 extra byte for paths end
	}
	bufferSize++ // Advance 1 extra byte for extension end

	return bufferSize, filesSize
}

func (vpkTree *VpkTree) write(buf []byte) error {
	pointer := 0
	for ext, paths := range vpkTree.tree {
		copy(buf[pointer:], ext)
		pointer += len(ext) + 1 // Advance 1 extra byte for \0

		for path, files := range paths {
			copy(buf[pointer:], path)
			pointer += len(path) + 1 // Advance 1 extra byte for \0

			for file, entry := range files {
				copy(buf[pointer:], file)
				pointer += len(file) + 1                                                             // Advance 1 extra byte for \0
				binary.LittleEndian.PutUint32(buf[pointer+4:], 0)                                    // CRC
				putUint16LE(buf[pointer+4:], 0)                                                      // PreloadBytes
				putUint16LE(buf[pointer+6:], DirectoryArchiveIndex /*TODO: consider multi archive*/) // ArchiveIndex
				binary.LittleEndian.PutUint32(buf[pointer+8:], entry.offset)                         // EntryOffset offset is relative to the end of the directory tree
				binary.LittleEndian.PutUint32(buf[pointer+12:], uint32(len(entry.content)))          // EntryLength
				putUint16LE(buf[pointer+16:], EntryTerminator)                                       // EntryTerminator
				pointer += EntryHeaderLength
			}
			pointer++ // Advance 1 extra byte for files end
		}
		pointer++ // Advance 1 extra byte for paths end
	}
	pointer++ // Advance 1 extra byte for extensions end

	return nil
}

// putUint16LE stores v into b[0:2] little endian.
func putUint16LE(b []byte, v uint16) {
	_ = b[1] // early bounds check to guarantee safety of writes below
	b[0] = byte(v)
	b[1] = byte(v >> 8)
}
