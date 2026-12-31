// Package artwork embeds the dark theme artwork and maps transfer metadata
// to relative PNG paths. Classification never opens the local or remote file.
package artwork

import (
	"embed"
	"path"
	"strings"
)

//go:embed device file folder
var images embed.FS

// Read returns the transparent PNG for a path returned by Device or Cover.
func Read(name string) ([]byte, error) { return images.ReadFile(name) }

// Device accepts a reported model or form factor, independent of the peer's nickname.
func Device(model string) string {
	key := strings.ToLower(strings.TrimSpace(model))
	key = strings.NewReplacer(" ", "", "-", "", "_", "").Replace(key)
	for _, family := range []string{"macbook", "imac", "iphone", "ipad", "macmini", "macstudio", "macpro"} {
		if strings.HasPrefix(key, family) {
			key = family
			break
		}
	}
	switch key {
	case "windowslaptop", "notebook", "laptop", "windowsnotebook":
		return "device/windows-laptop.png"
	case "windowsdesktop", "desktop", "pc", "windows", "win32", "win64":
		return "device/windows-desktop.png"
	case "macbook", "imac", "iphone", "ipad":
		return "device/" + key + ".png"
	case "macmini", "macstudio", "macpro":
		return "device/mac-" + key[3:] + ".png"
	case "ios":
		return "device/iphone.png"
	case "ipados":
		return "device/ipad.png"
	case "androidphone", "android", "安卓手机":
		return "device/android-phone.png"
	case "androidtablet", "androidpad", "安卓平板":
		return "device/android-tablet.png"
	}
	return "device/generic.png"
}

var folders = aliases(map[string]string{
	"documents": "documents document docs 文档 我的文档 文件资料",
	"pictures":  "pictures photos images photo image 图片 照片 相册 我的图片",
	"videos":    "video videos movies films 视频 影片 电影",
	"music":     "music audio sounds 音乐 音频",
	"downloads": "download downloads 下载",
	"desktop":   "desktop 桌面",
	"code":      "code src source sources projects repos github 源码 项目源码 代码 源代码",
	"design":    "design designs assets artwork 设计 设计图 设计素材 素材",
	"archives":  "archive archives compressed 归档 压缩包",
	"backup":    "backup backups 备份 备份文件",
	"camera":    "dcim camera 相机 胶卷 相机胶卷",
})

var extensions = aliases(map[string]string{
	"text":         "txt text md markdown rst log ini cfg conf toml srt vtt ass",
	"pdf":          "pdf",
	"document":     "doc docx docm dot dotx odt rtf pages wps",
	"spreadsheet":  "xls xlsx xlsm xlsb ods csv tsv numbers et",
	"presentation": "ppt pptx pptm pps ppsx odp key dps",
	"image":        "jpg jpeg jpe jfif png apng webp gif bmp tif tiff svg ico heif heic avif dng cr2 cr3 nef arw raf rw2 raw jxl",
	"video":        "mp4 mov mkv webm m4v avi mpg mpeg m2ts mts wmv flv 3gp ogv vob",
	"audio":        "mp3 m4a m4b wav flac wma aac ogg oga opus aif aiff alac amr caf mid midi",
	"archive":      "zip zipx 7z rar tar gz gzip bzip2 bz2 xz zst tgz tbz tbz2 txz cab lz4",
	"code":         "go swift m mm h c cc cpp cxx hpp cs java js jsx ts tsx vue html htm css scss py rb php rs kt kts dart lua sh bat cmd ps1 sql xml yaml yml gradle",
	"design":       "psd psb ai eps sketch fig xd indd afdesign blender blend cdr dwg",
	"app":          "exe msi msix appx apk aab ipa pkg deb rpm appimage",
	"disk":         "iso img dmg vhd vhdx vmdk nrg",
	"font":         "ttf otf ttc woff woff2 eot",
	"data":         "json jsonl sqlite sqlite3 db db3 mdb accdb parquet",
})

func aliases(groups map[string]string) map[string]string {
	out := map[string]string{}
	for category, names := range groups {
		for _, name := range strings.Fields(names) {
			out[name] = category
		}
	}
	return out
}

// Cover uses the transfer entry's type before its name. Paths may use either
// separator. Unknown folders and files have distinct generic assets.
func Cover(name string, isDir bool) string {
	name = strings.ToLower(path.Base(strings.ReplaceAll(name, "\\", "/")))
	if isDir {
		if id, ok := folders[name]; ok {
			return "folder/" + id + ".png"
		}
		return "folder/generic.png"
	}
	switch name {
	case ".gitignore", ".gitattributes", ".editorconfig", ".env", "readme", "license":
		return "file/text.png"
	case "makefile", "dockerfile":
		return "file/code.png"
	}
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		if id, ok := extensions[name[i+1:]]; ok {
			return "file/" + id + ".png"
		}
	}
	return "file/generic.png"
}
