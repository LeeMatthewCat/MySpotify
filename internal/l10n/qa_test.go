package l10n

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

type qaViolation struct {
	rule string
	msg  string
}

type blacklistedTerm struct {
	term       string
	suggestion string
}

var zhHantBlacklist = []blacklistedTerm{
	// GLOSSARY.md _Avoid_ terms
	{"文件夾", "資料夾"},
	{"默認", "預設"},
	{"菜單", "選單"},
	{"功能表", "選單"},
	{"界面", "介面"},
	{"內存", "記憶體"},
	{"緩存", "快取"},
	{"保存", "儲存"},
	{"登錄", "登入"},
	{"註銷", "登出 / 刪除帳號"},
	{"退出", "登出 / 結束 / 離開"},
	{"歌單", "播放清單"},
	{"我喜歡的音樂", "已按讚的歌曲"},
	{"播放隊列", "待播清單"},
	{"佇列", "待播清單"},
	{"播客", "Podcast"},
	{"歌手", "藝人"},
	{"關注", "追蹤 / 粉絲"},
	{"循環", "重複播放"},
	{"快捷鍵", "快速鍵"},
	{"賬戶", "帳號"},
	{"賬號", "帳號"},
	{"帳戶", "帳號"},
	{"視頻", "影片"},
	{"音頻", "音訊"},
	{"設備", "裝置 / 音響"},
	// Additional Mainland / OpenCC one-to-many error terms
	{"網絡", "網路"},
	{"服務器", "伺服器"},
	{"服務端", "伺服器端"},
	{"客戶端", "使用者端"},
	{"用戶", "使用者"},
	{"項目", "專案"},
	{"支持", "支援"},
	{"崩潰", "當機"},
	{"閃退", "當機"},
	{"鏈接", "連結"},
	{"郵箱", "信箱 / 電子郵件"},
	{"磁盤", "磁碟"},
	{"硬盤", "硬碟"},
	{"數據庫", "資料庫"},
	{"設置", "設定"},
	{"刷新", "重新整理"},
	{"幫助文檔", "說明文件"},
	{"打印機", "印表機"},
	{"導出", "匯出"},
	{"導入", "匯入"},
	{"均衡器", "等化器"},
	{"界麵", "介面"},
	{"髮送", "發送"},
	{"主乾", "主幹"},
	{"復蓋", "覆蓋"},
	{"日歷", "日曆"},
}

var (
	rePrintfVerb      = regexp.MustCompile(`%(?:\[[0-9]+\])?[-+ #0]*(?:[0-9]+)?(?:\.[0-9]+)?(?:\[[0-9]+\])?[a-zA-Z]`)
	reICUPlaceholder  = regexp.MustCompile(`\{[a-zA-Z0-9_]+\}`)
	reURL             = regexp.MustCompile(`https?://[^\s、，。；：！？）」』]+`)
	reCurlyQuotes     = regexp.MustCompile(`[\x{201c}\x{201d}\x{2018}\x{2019}]`)
	reHalfWidthPunct  = regexp.MustCompile(`[\p{Han}][,?!;:]|[,?!;:][\p{Han}]`)
	rePanguHanASCII   = regexp.MustCompile(`[\p{Han}][a-zA-Z0-9]|[a-zA-Z0-9][\p{Han}]`)
	reASCIIWord       = regexp.MustCompile(`[a-zA-Z]{3,}`)
)

func extractPlaceholders(s string) []string {
	cleaned := strings.ReplaceAll(s, "%%", "")
	var out []string
	out = append(out, rePrintfVerb.FindAllString(cleaned, -1)...)
	out = append(out, reICUPlaceholder.FindAllString(cleaned, -1)...)
	slices.Sort(out)
	return out
}

func stripForTextChecks(s string) string {
	cleaned := strings.ReplaceAll(s, "%%", "")
	cleaned = rePrintfVerb.ReplaceAllString(cleaned, "")
	cleaned = reICUPlaceholder.ReplaceAllString(cleaned, "")
	cleaned = reURL.ReplaceAllString(cleaned, "")
	return cleaned
}

func hasBareProxyTerm(target string) bool {
	rest := target
	for {
		idx := strings.Index(rest, "代理")
		if idx < 0 {
			return false
		}
		after := rest[idx+len("代理"):]
		if !strings.HasPrefix(after, "伺服器") {
			return true
		}
		rest = after
	}
}

func hasLoneEllipsis(target string) bool {
	runes := []rune(target)
	for i := 0; i < len(runes); {
		if runes[i] != '…' {
			i++
			continue
		}
		j := i
		for j < len(runes) && runes[j] == '…' {
			j++
		}
		if j-i != 2 {
			return true
		}
		i = j
	}
	return false
}

var loadStrictSimplifiedChars = sync.OnceValue(func() map[rune]rune {
	data, err := os.ReadFile("../lyrics/STCharacters.txt")
	if err != nil {
		panic(err)
	}
	m := make(map[rune]rune)
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(rawLine, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		kr := []rune(k)
		cands := strings.Fields(v)
		if len(kr) == 1 && len(cands) > 0 && !slices.Contains(cands, k) {
			if vr := []rune(cands[0]); len(vr) > 0 {
				m[kr[0]] = vr[0]
			}
		}
	}
	return m
})

type simplifiedPair struct {
	simp rune
	trad rune
}

func validateZhHantEntry(key, source, target string) []qaViolation {
	var out []qaViolation
	if strings.TrimSpace(target) == "" {
		return []qaViolation{{rule: "EmptyTranslation", msg: "translation is empty"}}
	}

	strictSimp := loadStrictSimplifiedChars()
	var simp []simplifiedPair
	seenSimp := make(map[rune]bool)
	for _, r := range target {
		if trad, ok := strictSimp[r]; ok && !seenSimp[r] {
			seenSimp[r] = true
			simp = append(simp, simplifiedPair{simp: r, trad: trad})
		}
	}

	srcPH := extractPlaceholders(source)
	tgtPH := extractPlaceholders(target)
	if !slices.Equal(srcPH, tgtPH) {
		out = append(out, qaViolation{
			rule: "PlaceholderMismatch",
			msg:  fmt.Sprintf("placeholders %v != source %v", tgtPH, srcPH),
		})
	}

	if strings.TrimSpace(source) == strings.TrimSpace(target) {
		stripped := stripForTextChecks(source)
		if (reASCIIWord.MatchString(stripped) && !strings.Contains(stripped, "_")) || len(simp) > 0 {
			out = append(out, qaViolation{
				rule: "Untranslated",
				msg:  "target equals source with untranslated text",
			})
		}
	}

	if len(simp) > 0 {
		parts := make([]string, 0, len(simp))
		for _, p := range simp {
			parts = append(parts, fmt.Sprintf("%c->%c", p.simp, p.trad))
		}
		out = append(out, qaViolation{
			rule: "SimplifiedCharacter",
			msg:  fmt.Sprintf("contains simplified characters: %s", strings.Join(parts, ", ")),
		})
	}

	for _, item := range zhHantBlacklist {
		if strings.Contains(target, item.term) {
			out = append(out, qaViolation{
				rule: "BlacklistedTerm",
				msg:  fmt.Sprintf("contains %q (use %q)", item.term, item.suggestion),
			})
		}
	}
	if hasBareProxyTerm(target) {
		out = append(out, qaViolation{
			rule: "BlacklistedTerm",
			msg:  `contains bare "代理" (use "代理伺服器")`,
		})
	}

	if reCurlyQuotes.MatchString(target) {
		out = append(out, qaViolation{
			rule: "InvalidQuotes",
			msg:  "contains curly quotes; use 「」 or 『』",
		})
	}

	if reHalfWidthPunct.MatchString(target) {
		out = append(out, qaViolation{
			rule: "HalfWidthPunctuation",
			msg:  "contains half-width punctuation adjacent to Han character",
		})
	}

	if strings.Contains(target, "...") || strings.Contains(target, "。。。") || hasLoneEllipsis(target) {
		out = append(out, qaViolation{
			rule: "InvalidEllipsis",
			msg:  "uses non-standard ellipsis; use ……",
		})
	}

	if rePanguHanASCII.MatchString(stripForTextChecks(target)) {
		out = append(out, qaViolation{
			rule: "PanguSpacingMissing",
			msg:  "missing Pangu space between Han and ASCII letter/digit",
		})
	}

	return out
}

// The zh-Hant catalog must pass every terminology, placeholder, quote, punctuation, ellipsis, and Pangu spacing QA rule.
func TestZhHantCatalogQA(t *testing.T) {
	read := func(name string) map[string]string {
		b, err := files.ReadFile(name + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]string
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	source := read("zh-Hans")
	target := read("zh-Hant")

	for key, srcVal := range source {
		if strings.HasPrefix(key, "@") {
			continue
		}
		tgtVal, ok := target[key]
		if !ok {
			t.Errorf("missing zh-Hant key %q", key)
			continue
		}
		for _, v := range validateZhHantEntry(key, srcVal, tgtVal) {
			t.Errorf("key %q (%q): [%s] %s", key, tgtVal, v.rule, v.msg)
		}
	}
	for key := range target {
		if strings.HasPrefix(key, "@") {
			continue
		}
		if _, ok := source[key]; !ok {
			t.Errorf("extra zh-Hant key %q not in source catalog", key)
		}
	}
}

// QA rules catch blacklisted terms, curly quotes, half-width punctuation, non-standard ellipses, missing Pangu spaces, and bad placeholders without false-alarming on URLs, brands, or protocols.
func TestZhHantQARules(t *testing.T) {
	negativeCases := []struct {
		name      string
		source    string
		target    string
		wantRules []string
	}{
		{"empty", "关闭", "   ", []string{"EmptyTranslation"}},
		{"untranslated", "Check for updates", "Check for updates", []string{"Untranslated"}},
		{"untranslated-simp-close", "关闭", "关闭", []string{"Untranslated", "SimplifiedCharacter"}},
		{"untranslated-simp-default", "默认", "默认", []string{"Untranslated", "SimplifiedCharacter"}},
		{"mixed-simplified", "默认设置", "預設设置", []string{"SimplifiedCharacter"}},
		{"placeholder-printf", "已用 %.1f GB", "已使用 %d GB", []string{"PlaceholderMismatch"}},
		{"placeholder-icu", "{count} 首", "{n} 首", []string{"PlaceholderMismatch"}},
		{"blacklist-default", "默认", "默認設定", []string{"BlacklistedTerm"}},
		{"blacklist-cache", "缓存", "緩存空間", []string{"BlacklistedTerm"}},
		{"blacklist-playlist", "歌单", "我的歌單", []string{"BlacklistedTerm"}},
		{"blacklist-queue", "播放队列", "佇列", []string{"BlacklistedTerm"}},
		{"blacklist-proxy-bare", "代理", "系統代理", []string{"BlacklistedTerm"}},
		{"blacklist-opencc", "界面", "使用者界麵", []string{"BlacklistedTerm"}},
		{"curly-quotes", "已添加", "已加入“已按讚的歌曲”", []string{"InvalidQuotes"}},
		{"half-width-comma", "你好，世界", "你好, 世界", []string{"HalfWidthPunctuation"}},
		{"half-width-colon", "来源：", "來源:", []string{"HalfWidthPunctuation"}},
		{"ascii-ellipsis", "正在加载…", "正在載入...", []string{"InvalidEllipsis"}},
		{"lone-ellipsis", "正在加载…", "正在載入…", []string{"InvalidEllipsis"}},
		{"pangu-missing-word", "打开 Spotify", "開啟Spotify", []string{"PanguSpacingMissing"}},
		{"pangu-missing-num", "共 5 首", "共5首", []string{"PanguSpacingMissing"}},
	}
	for _, tc := range negativeCases {
		t.Run("reject/"+tc.name, func(t *testing.T) {
			violations := validateZhHantEntry(tc.name, tc.source, tc.target)
			for _, wantRule := range tc.wantRules {
				found := false
				for _, v := range violations {
					if v.rule == wantRule {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("validateZhHantEntry(%q, %q) = %+v, want rule %q", tc.source, tc.target, violations, wantRule)
				}
			}
		})
	}

	positiveCases := []struct {
		name   string
		source string
		target string
	}{
		{"brand-and-pangu", "已登录 Spotify", "已登入 Spotify"},
		{"url-and-protocol", "代理说明", "請使用 https://example.com:8443/v1?a=1,2 或 socks5://127.0.0.1:7890 代理伺服器"},
		{"time-and-version", "每天 6:00 更新", "每天 6:00 更新"},
		{"proxy-full-term", "代理地址", "代理伺服器位址"},
		{"printf-formats", "歌词%s %.1f 秒（偏移 %+.1f 秒）", "歌詞%s %.1f 秒（偏移 %+.1f 秒）"},
		{"printf-percent-literal", "%d%%，装好会自己重新打开", "%d%%，安裝完成後會自動重新啟動"},
		{"icu-count", "{count} 首", "{count} 首"},
		{"compact-units", "%.1f亿", "%.1f億"},
		{"corner-quotes-ellipsis", "正在删除…", "確定要刪除「最愛」嗎……"},
		{"parenthesized-bitrate", "高音质 (256k)", "高音質 (256k)"},
		{"identical-play", "播放", "播放"},
		{"identical-saved", "已收藏", "已收藏"},
	}
	for _, tc := range positiveCases {
		t.Run("accept/"+tc.name, func(t *testing.T) {
			if violations := validateZhHantEntry(tc.name, tc.source, tc.target); len(violations) != 0 {
				t.Errorf("validateZhHantEntry(%q, %q) unexpected violations: %+v", tc.source, tc.target, violations)
			}
		})
	}
}
