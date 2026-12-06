package main

import (
	"regexp"
	"strings"
)

var languageNames = map[string]string{
	"ja-JP":  "日本語",
	"en-US":  "English",
	"en-IN":  "English (India)",
	"id-ID":  "Bahasa Indonesia",
	"ms-MY":  "Bahasa Melayu",
	"ca-ES":  "Català",
	"de-DE":  "Deutsch",
	"es-419": "Español (América Latina)",
	"es-ES":  "Español (España)",
	"fr-FR":  "Français",
	"it-IT":  "Italiano",
	"pl-PL":  "Polski",
	"pt-BR":  "Português (Brasil)",
	"pt-PT":  "Português (Portugal)",
	"vi-VN":  "Tiếng Việt",
	"tr-TR":  "Türkçe",
	"ru-RU":  "Русский",
	"ar-SA":  "العربية",
	"hi-IN":  "हिंदी",
	"ta-IN":  "தமிழ்",
	"te-IN":  "తెలుగు",
	"zh-CN":  "中文 (普通话)",
	"zh-HK":  "中文 (粵語)",
	"zh-TW":  "中文 (國語)",
	"ko-KR":  "한국어",
	"th-TH":  "ไทย",
}

// languageCodes maps a Crunchyroll locale to its ISO 639-2 code, used for the
// ffmpeg "language" stream tag so media servers can select tracks correctly.
var languageCodes = map[string]string{
	"ja-JP":  "jpn",
	"en-US":  "eng",
	"en-IN":  "eng",
	"id-ID":  "ind",
	"ms-MY":  "msa",
	"ca-ES":  "cat",
	"de-DE":  "deu",
	"es-419": "spa",
	"es-ES":  "spa",
	"fr-FR":  "fra",
	"it-IT":  "ita",
	"pl-PL":  "pol",
	"pt-BR":  "por",
	"pt-PT":  "por",
	"vi-VN":  "vie",
	"tr-TR":  "tur",
	"ru-RU":  "rus",
	"ar-SA":  "ara",
	"hi-IN":  "hin",
	"ta-IN":  "tam",
	"te-IN":  "tel",
	"zh-CN":  "zho",
	"zh-HK":  "zho",
	"zh-TW":  "zho",
	"ko-KR":  "kor",
	"th-TH":  "tha",
}

var (
	// Characters that are illegal in Windows filenames or break the final path.
	illegalFilenameChars = regexp.MustCompile(`[\\/:*?"<>|'’\x60“”]`)
	underscoreRuns       = regexp.MustCompile(`_+`)
)

// codecToVideoName maps a DASH codecs attribute value to a human-readable video
// encoding name used by the scene output filename format.
func codecToVideoName(codec string) string {
	codec = strings.ToLower(strings.TrimSpace(codec))
	if strings.HasPrefix(codec, "avc1") || strings.HasPrefix(codec, "avc3") {
		return "H.264"
	}
	if strings.HasPrefix(codec, "hev1") || strings.HasPrefix(codec, "hvc1") {
		return "H.265"
	}
	if strings.HasPrefix(codec, "vp9") || strings.HasPrefix(codec, "vp09") {
		return "VP9"
	}
	if strings.HasPrefix(codec, "av01") {
		return "AV1"
	}
	if codec == "" {
		return "H.264"
	}
	return strings.ToUpper(codec)
}

// codecToAudioName maps a DASH codecs attribute value to a human-readable audio
// type name used by the scene output filename format.
func codecToAudioName(codec string) string {
	codec = strings.ToLower(strings.TrimSpace(codec))
	if strings.HasPrefix(codec, "mp4a") {
		return "AAC2.0"
	}
	if strings.HasPrefix(codec, "ac-3") {
		return "DD5.1"
	}
	if strings.HasPrefix(codec, "ec-3") {
		return "DDP5.1"
	}
	if strings.HasPrefix(codec, "opus") {
		return "Opus2.0"
	}
	if codec == "" {
		return "AAC2.0"
	}
	return strings.ToUpper(codec)
}

// audioLangCode maps a Crunchyroll locale to the 3-letter scene format tag
// (JPN, ENG, etc.) used by the scene output filename format.
func audioLangCode(locale string) string {
	code := languageCodes[locale]
	if code == "" {
		code = locale
	}
	return strings.ToUpper(code)
}

// sanitizeFilename replaces characters that cannot appear in a filename with
// underscores, collapses the resulting runs, and trims trailing spaces and dots
// that Windows silently strips. Empty input yields "Unknown".
func sanitizeFilename(name string) string {
	if name == "" {
		return "Unknown"
	}
	res := illegalFilenameChars.ReplaceAllString(name, "_")
	res = underscoreRuns.ReplaceAllString(res, "_")
	return strings.TrimRight(res, " .")
}
