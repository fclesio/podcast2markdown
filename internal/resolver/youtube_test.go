package resolver

import "testing"

func subsOf(keys ...string) map[string][]ytSub {
	m := map[string][]ytSub{}
	for _, k := range keys {
		m[k] = []ytSub{{Ext: "srt"}}
	}
	return m
}

func TestNormalizeLang(t *testing.T) {
	for in, want := range map[string]string{"en-US": "en", "pt_BR": "pt", "DE": "de", "": ""} {
		if got := normalizeLang(in); got != want {
			t.Errorf("normalizeLang(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOriginalLanguage(t *testing.T) {
	cases := []struct {
		name string
		info ytDlpInfo
		want string
	}{
		{"reported", ytDlpInfo{Language: "pt-BR"}, "pt"},
		{"from -orig captions", ytDlpInfo{AutoSubs: subsOf("en", "pt", "pt-orig", "de")}, "pt"},
		{"unknown", ytDlpInfo{AutoSubs: subsOf("en", "de")}, ""},
	}
	for _, tc := range cases {
		if got := originalLanguage(tc.info); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestHasCaptionsForLangIgnoresOtherLanguages(t *testing.T) {
	// A Portuguese video: YouTube offers an automatic English translation,
	// which must not count as captions for it.
	auto := subsOf("pt-orig", "pt", "en", "de")
	if !hasCaptionsForLang(nil, auto, "pt") {
		t.Error("pt captions exist for a pt video")
	}
	if hasCaptionsForLang(nil, subsOf("en", "de"), "pt") {
		t.Error("translations into other languages are not pt captions")
	}
	if !hasCaptionsForLang(subsOf("pt-BR"), nil, "pt") {
		t.Error("uploaded pt-BR captions count for pt")
	}
	if hasCaptionsForLang(subsOf("en"), auto, "") {
		t.Error("unknown language must not use captions")
	}
}
