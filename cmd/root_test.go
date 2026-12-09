package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSpotifyEpisodeID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk", "4rOoJ6Egrf8K2IrywzwOMk"},
		{"https://open.spotify.com/episode/4rOoJ6Egrf8K2IrywzwOMk?si=abc123", "4rOoJ6Egrf8K2IrywzwOMk"},
		{"https://example.com/not-spotify", ""},
	}
	for _, tc := range cases {
		var got string
		if m := reSpotify.FindStringSubmatch(tc.in); len(m) >= 2 {
			got = m[1]
		}
		if got != tc.want {
			t.Errorf("reSpotify on %q = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSanitizePath(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"The Knowledge Project_The Art of Clear Thinking", "The_Knowledge_Project_The_Art_of_Clear_Thinking"},
		{"Hello: World!", "Hello_World"},
		{"episode/name", "episodename"},
	}
	for _, tc := range cases {
		got := sanitizePath(tc.in)
		if got != tc.want {
			t.Errorf("sanitizePath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveOutputBase(t *testing.T) {
	tmp := t.TempDir()
	// point config to a non-existent file so tests are hermetic
	t.Setenv("PODCAST2MARKDOWN_CONFIG", filepath.Join(tmp, "config.json"))

	// flag set
	flagOutput = "/tmp/out1"
	t.Setenv(envOutputDir, "")
	if got := resolveOutputBase(); got != "/tmp/out1" {
		t.Errorf("flag override: got %q", got)
	}
	// env only
	flagOutput = ""
	t.Setenv(envOutputDir, "/tmp/out2")
	if got := resolveOutputBase(); got != "/tmp/out2" {
		t.Errorf("env override: got %q", got)
	}
	// config file
	flagOutput = ""
	t.Setenv(envOutputDir, "")
	cfgPath := filepath.Join(tmp, "config.json")
	data, _ := json.Marshal(map[string]string{"default_output_dir": "/tmp/from-config"})
	os.WriteFile(cfgPath, data, 0600)
	if got := resolveOutputBase(); got != "/tmp/from-config" {
		t.Errorf("config override: got %q want %q", got, "/tmp/from-config")
	}
	// default (no flag, no env, no config)
	os.Remove(cfgPath)
	if got := resolveOutputBase(); got != defaultOutputDir {
		t.Errorf("default: got %q want %q", got, defaultOutputDir)
	}
}

func TestPrepareOutDirRemovesNewFolderOnFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Episode")
	cleanup, err := prepareOutDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "partial.mp3"), []byte("x"), 0644)
	runErr := os.ErrDeadlineExceeded
	cleanup(&runErr)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("new folder should be removed after a failed run, stat err = %v", err)
	}
}

func TestPrepareOutDirKeepsFolderOnSuccess(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Episode")
	cleanup, err := prepareOutDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var runErr error
	cleanup(&runErr)
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("folder should stay after a successful run: %v", err)
	}
}

func TestPrepareOutDirKeepsExistingFolderOnFailure(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "transcript.md"), []byte("old"), 0644)
	cleanup, err := prepareOutDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	runErr := os.ErrDeadlineExceeded
	cleanup(&runErr)
	if _, err := os.Stat(filepath.Join(dir, "transcript.md")); err != nil {
		t.Fatalf("folder from an earlier run must not be removed: %v", err)
	}
}

func TestEnclosureExt(t *testing.T) {
	cases := []struct {
		url, mime, want string
	}{
		{"https://cdn.example.com/ep1.mp3?token=abc", "", ".mp3"},
		{"https://cdn.example.com/ep1.M4A", "audio/mpeg", ".m4a"},
		{"https://cdn.example.com/stream/12345", "audio/x-m4a", ".m4a"},
		{"https://cdn.example.com/stream/12345", "audio/aac; charset=binary", ".aac"},
		{"https://cdn.example.com/track.php?id=1", "audio/ogg", ".ogg"},
		{"https://cdn.example.com/stream/12345", "", ".mp3"},
		{"https://cdn.example.com/stream/12345", "application/octet-stream", ".mp3"},
	}
	for _, tc := range cases {
		if got := enclosureExt(tc.url, tc.mime); got != tc.want {
			t.Errorf("enclosureExt(%q, %q) = %q, want %q", tc.url, tc.mime, got, tc.want)
		}
	}
}

func TestItemDirName(t *testing.T) {
	cases := []struct {
		title, id, want string
	}{
		{"Hello: World!", "fij_ixfjiZE", "Hello_World__fij_ixfjiZE"},
		{"Hello: World!", "a-b/c", "Hello_World__a-bc"},
		{"Hello World", "", "Hello_World"},
		{"!!!", "26oID8OpccbtqB5Ai98Wme", "26oID8OpccbtqB5Ai98Wme"},
	}
	for _, tc := range cases {
		if got := itemDirName(tc.title, tc.id); got != tc.want {
			t.Errorf("itemDirName(%q, %q) = %q, want %q", tc.title, tc.id, got, tc.want)
		}
	}
}

func TestFileIDFollowsContents(t *testing.T) {
	dir := t.TempDir()
	a, b, c := filepath.Join(dir, "a.mp3"), filepath.Join(dir, "b.mp3"), filepath.Join(dir, "c.mp3")
	os.WriteFile(a, []byte("same"), 0644)
	os.WriteFile(b, []byte("same"), 0644)
	os.WriteFile(c, []byte("other"), 0644)
	ida, _ := fileID(a)
	idb, _ := fileID(b)
	idc, _ := fileID(c)
	if len(ida) != 10 || ida != idb || ida == idc {
		t.Fatalf("ids: a=%q b=%q c=%q", ida, idb, idc)
	}
}

func TestReadInputList(t *testing.T) {
	p := filepath.Join(t.TempDir(), "list.txt")
	os.WriteFile(p, []byte("# my list\n\nhttps://youtu.be/fij_ixfjiZE\n  ./ep.mp3  \r\n# done\nhttps://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme\n"), 0644)
	got, err := readInputList(p)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://youtu.be/fij_ixfjiZE", "./ep.mp3", "https://open.spotify.com/episode/26oID8OpccbtqB5Ai98Wme"}
	if len(got) != len(want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("line %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestReadInputListMissingFile(t *testing.T) {
	if _, err := readInputList(filepath.Join(t.TempDir(), "nope.txt")); err == nil {
		t.Fatal("want error for a missing list file")
	}
}

func TestRunBatchContinuesAndListsFailures(t *testing.T) {
	base := t.TempDir()
	var seen []string
	runItem := func(input, _ string) error {
		seen = append(seen, input)
		if input == "bad" {
			return os.ErrNotExist
		}
		return nil
	}
	err := runBatch([]string{"good1", "bad", "good2"}, base, runItem)
	if err == nil {
		t.Fatal("want error when an item fails")
	}
	if len(seen) != 3 {
		t.Fatalf("batch stopped early, ran %q", seen)
	}
	got, _ := readInputList(filepath.Join(base, failedListName))
	if len(got) != 1 || got[0] != "bad" {
		t.Fatalf("failed list = %q, want [bad]", got)
	}

	// A clean rerun clears the stale list.
	if err := runBatch([]string{"good1", "good2"}, base, runItem); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, failedListName)); !os.IsNotExist(err) {
		t.Fatalf("stale failed list should be removed, stat err = %v", err)
	}
}

func TestYouTubeIDFromURL(t *testing.T) {
	cases := map[string]string{
		"https://www.youtube.com/watch?v=fij_ixfjiZE":            "fij_ixfjiZE",
		"https://www.youtube.com/watch?list=x&v=fij_ixfjiZE&t=3": "fij_ixfjiZE",
		"https://youtu.be/fij_ixfjiZE?si=abc":                    "fij_ixfjiZE",
		"https://www.youtube.com/shorts/fij_ixfjiZE":             "fij_ixfjiZE",
		"https://www.youtube.com/live/fij_ixfjiZE":               "fij_ixfjiZE",
	}
	for in, want := range cases {
		m := reYTID.FindStringSubmatch(in)
		if m == nil || m[1] != want {
			t.Errorf("reYTID on %q = %v, want %q", in, m, want)
		}
	}
}

func TestCheckDone(t *testing.T) {
	base := t.TempDir()
	done := filepath.Join(base, "Some_Title__fij_ixfjiZE")
	half := filepath.Join(base, "Other__abcdefghijk")
	os.MkdirAll(done, 0755)
	os.MkdirAll(half, 0755)
	os.WriteFile(filepath.Join(done, "transcript.md"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(done, "metadata.json"), []byte("{}"), 0644)
	os.WriteFile(filepath.Join(half, "transcript.md"), []byte("x"), 0644)

	if err := checkDone(base, "fij_ixfjiZE"); err == nil {
		t.Error("finished folder should be reported as done")
	}
	if err := checkDone(base, "abcdefghijk"); err != nil {
		t.Errorf("folder without metadata.json is not done: %v", err)
	}
	if err := checkDone(base, "ixfjiZE"); err != nil {
		t.Errorf("partial id must not match: %v", err)
	}
	flagForce = true
	defer func() { flagForce = false }()
	if err := checkDone(base, "fij_ixfjiZE"); err != nil {
		t.Errorf("--force must bypass the check: %v", err)
	}
}

func TestRunBatchCountsSkippedAsSuccess(t *testing.T) {
	base := t.TempDir()
	runItem := func(input, _ string) error {
		if input == "old" {
			return &alreadyDoneError{dir: "x"}
		}
		return nil
	}
	if err := runBatch([]string{"old", "new"}, base, runItem); err != nil {
		t.Fatalf("skipped items must not fail the run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, failedListName)); !os.IsNotExist(err) {
		t.Fatal("no failed list expected")
	}
}

func TestParseSpotifyPage(t *testing.T) {
	cases := []struct {
		name, page, title, show string
	}{
		{
			name: "current markup",
			page: `<title>Can&#x27;t Stop | Listen to the Podcast on Spotify</title>
<meta name="description" content="Listen to this episode from The Show on Spotify. Long text."/>
<meta property="og:title" content="Can&#x27;t Stop"/>
<meta property="og:description" content="The Show · Episode"/>`,
			title: "Can't Stop", show: "The Show",
		},
		{
			name: "older markup",
			page: `<title>Episode One | Podcast on Spotify</title>
<meta property="og:description" content="Listen to this episode from Old Show on Spotify."/>`,
			title: "Episode One", show: "Old Show",
		},
		{
			name:  "title suffix only",
			page:  `<title>Episode Two - Tail Show | Spotify</title>`,
			title: "Episode Two - Tail Show", show: "Tail Show",
		},
	}
	for _, tc := range cases {
		title, show := parseSpotifyPage(tc.page)
		if title != tc.title || show != tc.show {
			t.Errorf("%s: got (%q, %q), want (%q, %q)", tc.name, title, show, tc.title, tc.show)
		}
	}
}

func TestSanitizePathKeepsLongAccentedTitlesValid(t *testing.T) {
	for pad := 0; pad < 4; pad++ {
		title := strings.Repeat("x", pad) + strings.Repeat("ação", 60)
		got := sanitizePath(title)
		if !utf8.ValidString(got) || len(got) > 180 {
			t.Errorf("pad=%d: invalid or too long name (%d bytes, valid=%v)", pad, len(got), utf8.ValidString(got))
		}
		if err := os.Mkdir(filepath.Join(t.TempDir(), got+"__abcdefghijk"), 0755); err != nil {
			t.Errorf("pad=%d: %v", pad, err)
		}
	}
}

func TestAppleLinks(t *testing.T) {
	ep := "https://podcasts.apple.com/us/podcast/the-character-traits/id332516054?i=1000534711721&uo=4"
	if m := reApple.FindStringSubmatch(ep); m == nil || m[1] != "332516054" {
		t.Errorf("show id: %v", m)
	}
	if m := reAppleEp.FindStringSubmatch(ep); m == nil || m[1] != "1000534711721" {
		t.Errorf("episode id: %v", m)
	}
	show := "https://podcasts.apple.com/br/podcast/some-show/id332516054"
	if !reApple.MatchString(show) || reAppleEp.MatchString(show) {
		t.Error("a show link matches the show pattern but has no episode id")
	}
}

func TestAudioURLExt(t *testing.T) {
	cases := map[string]string{
		"https://cdn.example.com/show/ep%2012.mp3?token=x": ".mp3",
		"https://cdn.example.com/a.M4A":                    ".m4a",
		"https://example.com/episode/12":                   "",
		"https://example.com/page.html":                    "",
	}
	for in, want := range cases {
		if got := audioURLExt(in); got != want {
			t.Errorf("audioURLExt(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckLegacyDone(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "Me_at_the_zoo")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "transcript.md"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(`{"url":"https://www.youtube.com/watch?v=jNQXAC9IVRw"}`), 0644)

	if err := checkLegacyDone(base, "Me_at_the_zoo", "jNQXAC9IVRw"); err == nil {
		t.Error("v0.1.0 folder of the same video should count as done")
	}
	if err := checkLegacyDone(base, "Me_at_the_zoo", "otherVideoID"); err != nil {
		t.Errorf("same title, different video must not count: %v", err)
	}
	if err := checkLegacyDone(base, "Missing", "jNQXAC9IVRw"); err != nil {
		t.Errorf("no folder: %v", err)
	}
}
