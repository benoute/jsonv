package jsonv

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatBodyValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty object",
			input: `{}`,
			want:  `<div id="json">{ }</div>`,
		},
		{
			name:  "empty array",
			input: `[]`,
			want:  `<div id="json">[ ]</div>`,
		},
		{
			name:  "null",
			input: `null`,
			want:  `<div id="json"><span class="null">null</span></div>`,
		},
		{
			name:  "true",
			input: `true`,
			want:  `<div id="json"><span class="bool">true</span></div>`,
		},
		{
			name:  "false",
			input: `false`,
			want:  `<div id="json"><span class="bool">false</span></div>`,
		},
		{
			name:  "number",
			input: `1`,
			want:  `<div id="json"><span class="num">1</span></div>`,
		},
		{
			name:  "negative float with exponent",
			input: `-12.34e+5`,
			want:  `<div id="json"><span class="num">-12.34e+5</span></div>`,
		},
		{
			name:  "preserves big integer exact precision",
			input: `{"id": 9117199254740991, "huge": 9007199254740993123456789}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.id"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.id"><span class="q">&quot;</span>id<span class="q">&quot;</span></span>: <span class="num">9117199254740991</span>,</li>` +
				`<li data-path="$.huge"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.huge"><span class="q">&quot;</span>huge<span class="q">&quot;</span></span>: <span class="num">9007199254740993123456789</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "preserves key order",
			input: `{"z": 1, "a": 2, "m": 3}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.z"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.z"><span class="q">&quot;</span>z<span class="q">&quot;</span></span>: <span class="num">1</span>,</li>` +
				`<li data-path="$.a"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.a"><span class="q">&quot;</span>a<span class="q">&quot;</span></span>: <span class="num">2</span>,</li>` +
				`<li data-path="$.m"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.m"><span class="q">&quot;</span>m<span class="q">&quot;</span></span>: <span class="num">3</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "quoted property name numeric key and html escaping",
			input: `{"@some.text": "thr<h1>ee", "": "18", "0": true}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$[&quot;@some.text&quot;]"><span class="spacer">&nbsp;&nbsp;</span><span class="prop quoted" title="$[&quot;@some.text&quot;]"><span class="q">&quot;</span>@some.text<span class="q">&quot;</span></span>: <span class="string">&quot;thr&lt;h1&gt;ee&quot;</span>,</li>` +
				`<li data-path="$[&quot;&quot;]"><span class="spacer">&nbsp;&nbsp;</span><span class="prop quoted" title="$[&quot;&quot;]"><span class="q">&quot;</span><span class="q">&quot;</span></span>: <span class="string">&quot;18&quot;</span>,</li>` +
				`<li data-path="$[&quot;0&quot;]"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$[&quot;0&quot;]"><span class="q">&quot;</span>0<span class="q">&quot;</span></span>: <span class="bool">true</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "clickable URLs and non-URLs",
			input: `{"link": "https://example.com/a?b=1&c=2", "notLink": "http://example.com is great", "xss": "javascript:alert(1)"}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.link"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.link"><span class="q">&quot;</span>link<span class="q">&quot;</span></span>: <a href="https://example.com/a?b=1&amp;c=2" rel="noopener noreferrer"><span class="q">&quot;</span>https://example.com/a?b=1&amp;c=2<span class="q">&quot;</span></a>,</li>` +
				`<li data-path="$.notLink"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.notLink"><span class="q">&quot;</span>notLink<span class="q">&quot;</span></span>: <span class="string">&quot;http://example.com is great&quot;</span>,</li>` +
				`<li data-path="$.xss"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.xss"><span class="q">&quot;</span>xss<span class="q">&quot;</span></span>: <span class="string">&quot;javascript:alert(1)&quot;</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "unicode escapes surrogate pairs and nulls",
			input: `{"jp": "明日がある。", "emoji": "\uD83D\uDE00", "nulls": "\u0000*\u0000", "quote": "\"value\u201d"}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.jp"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.jp"><span class="q">&quot;</span>jp<span class="q">&quot;</span></span>: <span class="string">&quot;明日がある。&quot;</span>,</li>` +
				`<li data-path="$.emoji"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.emoji"><span class="q">&quot;</span>emoji<span class="q">&quot;</span></span>: <span class="string">&quot;😀&quot;</span>,</li>` +
				`<li data-path="$.nulls"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.nulls"><span class="q">&quot;</span>nulls<span class="q">&quot;</span></span>: <span class="string">&quot;\u0000*\u0000&quot;</span>,</li>` +
				`<li data-path="$.quote"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.quote"><span class="q">&quot;</span>quote<span class="q">&quot;</span></span>: <span class="string">&quot;\&quot;value”&quot;</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "single quotes escaped",
			input: `{"hey": "g'uy'"}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.hey"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.hey"><span class="q">&quot;</span>hey<span class="q">&quot;</span></span>: <span class="string">&quot;g&apos;uy&apos;&quot;</span></li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
		{
			name:  "nested array inside object with array item paths",
			input: `{"arr":[1,2,"a"]}`,
			want: `<div id="json"><span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>{<ul class="obj collapsible">` +
				`<li data-path="$.arr"><span class="spacer">&nbsp;&nbsp;</span><span class="prop" title="$.arr"><span class="q">&quot;</span>arr<span class="q">&quot;</span></span>: <span class="collapser" role="button" aria-expanded="true" tabindex="0"></span>[<ul class="array collapsible">` +
				`<li data-path="$.arr[0]"><span class="spacer">&nbsp;&nbsp;&nbsp;&nbsp;</span><span class="num">1</span>,</li>` +
				`<li data-path="$.arr[1]"><span class="spacer">&nbsp;&nbsp;&nbsp;&nbsp;</span><span class="num">2</span>,</li>` +
				`<li data-path="$.arr[2]"><span class="spacer">&nbsp;&nbsp;&nbsp;&nbsp;</span><span class="string">&quot;a&quot;</span></li>` +
				`</ul><span class="spacer">&nbsp;&nbsp;</span>]</li>` +
				`</ul><span class="spacer"></span>}</div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatBody(tt.input)
			if !got.OK {
				t.Fatalf("FormatBody(%q) OK = false, html = %s", tt.input, got.HTML)
			}
			if got.HTML != tt.want {
				t.Errorf("FormatBody(%q) mismatch:\ngot:  %s\nwant: %s", tt.input, got.HTML, tt.want)
			}
		})
	}
}

func TestFormatBodyErrors(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantContain []string
	}{
		{
			name:        "empty input",
			input:       "",
			wantContain: []string{`id="error"`, `line 1, column 1`},
		},
		{
			name:        "trailing comma",
			input:       "{\n  \"a\": 1,\n}",
			wantContain: []string{`id="error"`, `line 3, column 1`, `<span class="errorline"><span class="errorcolumn">}</span></span>`},
		},
		{
			name:        "leading zero number",
			input:       `{"a": 01}`,
			wantContain: []string{`id="error"`, `line 1, column 8`},
		},
		{
			name:        "trailing dot number",
			input:       `1.`,
			wantContain: []string{`id="error"`, `line 1, column 3`},
		},
		{
			name:        "invalid exponent",
			input:       `1e+`,
			wantContain: []string{`id="error"`, `line 1, column 4`},
		},
		{
			name:        "unescaped newline in string",
			input:       "\"hello\nworld\"",
			wantContain: []string{`id="error"`, `unescaped control character`, `line 1, column 7`},
		},
		{
			name:        "invalid escape",
			input:       `"\x20"`,
			wantContain: []string{`id="error"`, `invalid escape`, `line 1, column 3`},
		},
		{
			name:        "trailing garbage",
			input:       `{} extra`,
			wantContain: []string{`id="error"`, `unexpected trailing character`, `line 1, column 4`},
		},
		{
			name:        "xss in invalid json is escaped",
			input:       `<script>alert(1)</script>`,
			wantContain: []string{`id="error"`, `&lt;`, `script&gt;alert(1)&lt;/script&gt;`},
		},
		{
			name:        "unicode null replaced in error output",
			input:       "{\x00}",
			wantContain: []string{`id="error"`, "\uFFFD"},
		},
		{
			name:        "max nesting depth exceeded",
			input:       strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1),
			wantContain: []string{`id="error"`, `maximum nesting depth exceeded`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatBody(tt.input)
			if got.OK {
				t.Fatalf("FormatBody(%q) OK = true, want false", tt.input)
			}
			for _, sub := range tt.wantContain {
				if !strings.Contains(got.HTML, sub) {
					t.Errorf("FormatBody(%q) HTML missing %q\ngot: %s", tt.input, sub, got.HTML)
				}
			}
		})
	}
}

func TestFormatBodyAPICompat(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantOK      bool
		wantContain []string
		wantAbsent  []string
	}{
		{
			name:        "utf-8 bom stripped silently",
			input:       "\xEF\xBB\xBF{\"ok\":true}",
			wantOK:      true,
			wantContain: []string{`title="$.ok"`, `<span class="bool">true</span>`},
			wantAbsent:  []string{`class="jsonv-notice"`},
		},
		{
			name:        "google xssi prefix",
			input:       ")]}'\n{\"items\":[1,2]}",
			wantOK:      true,
			wantContain: []string{`class="jsonv-notice"`, `Stripped XSSI prefix`, `)]}&apos;`, `title="$.items"`},
		},
		{
			name:        "google xssi prefix with comma",
			input:       ")]}',\n[1,2]",
			wantOK:      true,
			wantContain: []string{`class="jsonv-notice"`, `)]}&apos;,`, `data-path="$[0]"`},
		},
		{
			name:        "while(1) xssi prefix",
			input:       "while(1);{\"user\":\"alice\"}",
			wantOK:      true,
			wantContain: []string{`class="jsonv-notice"`, `while(1);`, `title="$.user"`},
		},
		{
			name:        "for(;;) xssi prefix",
			input:       "for (;;); [true, false]",
			wantOK:      true,
			wantContain: []string{`class="jsonv-notice"`, `for (;;);`, `<span class="bool">true</span>`},
		},
		{
			name:        "ndjson multiple records",
			input:       "{\"id\":1}\n{\"id\":2}\n{\"id\":3}\n",
			wantOK:      true,
			wantContain: []string{`class="jsonv-notice"`, `NDJSON · 3 records`, `data-ndjson="true"`, `data-path="$[0]"`, `title="$[2].id"`},
		},
		{
			name:        "rfc 7464 json-seq record separators",
			input:       "\x1e{\"a\":1}\n\x1e{\"b\":2}\n",
			wantOK:      true,
			wantContain: []string{`NDJSON · 2 records`, `title="$[0].a"`, `title="$[1].b"`},
		},
		{
			name:        "xssi prefix with ndjson",
			input:       ")]}'\n{\"a\":1}\n{\"b\":2}",
			wantOK:      true,
			wantContain: []string{`NDJSON · 2 records`, `Stripped XSSI prefix`},
		},
		{
			name:        "same-line two objects still invalid",
			input:       `{"a":1} {"b":2}`,
			wantOK:      false,
			wantContain: []string{`id="error"`, `unexpected trailing character`, `line 1, column 9`},
		},
		{
			name:        "invalid second line in ndjson reports exact line",
			input:       "{\"a\":1}\n{\"b\": }",
			wantOK:      false,
			wantContain: []string{`id="error"`, `line 2, column 7`},
		},
		{
			name:        "invalid json after xssi reports exact line",
			input:       ")]}'\n{\"bad\": 01}",
			wantOK:      false,
			wantContain: []string{`id="error"`, `line 2, column 10`},
		},
		{
			name:        "bare xssi prefix without payload fails",
			input:       ")]}'",
			wantOK:      false,
			wantContain: []string{`id="error"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatBody(tt.input)
			if got.OK != tt.wantOK {
				t.Fatalf("FormatBody(%q) OK = %v, want %v\nhtml: %s", tt.input, got.OK, tt.wantOK, got.HTML)
			}
			for _, sub := range tt.wantContain {
				if !strings.Contains(got.HTML, sub) {
					t.Errorf("FormatBody(%q) HTML missing %q\ngot: %s", tt.input, sub, got.HTML)
				}
			}
			for _, sub := range tt.wantAbsent {
				if strings.Contains(got.HTML, sub) {
					t.Errorf("FormatBody(%q) HTML unexpectedly contained %q\ngot: %s", tt.input, sub, got.HTML)
				}
			}
		})
	}
}

func TestFormatDocument(t *testing.T) {
	okDoc := FormatDocument(`{"ok":true}`, "https://example.com/a.json", "chrome-extension://id/viewer.css")
	if !okDoc.OK {
		t.Fatalf("expected OK = true")
	}
	if !strings.Contains(okDoc.HTML, `<title>https://example.com/a.json</title>`) {
		t.Errorf("missing expected title in %s", okDoc.HTML)
	}
	if !strings.Contains(okDoc.HTML, `<link rel="stylesheet" type="text/css" href="chrome-extension://id/viewer.css">`) {
		t.Errorf("missing stylesheet link in %s", okDoc.HTML)
	}

	errDoc := FormatDocument(`{bad}`, "https://example.com/<bad>", "")
	if errDoc.OK {
		t.Fatalf("expected OK = false")
	}
	if !strings.Contains(errDoc.HTML, `<title>https://example.com/&lt;bad&gt; - Error</title>`) {
		t.Errorf("missing escaped error title in %s", errDoc.HTML)
	}
}

func FuzzFormatBody(f *testing.F) {
	seeds := []string{
		`{}`,
		`[]`,
		`{"a":[1,true,false,null,"https://example.com"]}`,
		`{"escaped":"\u0000\n\t\"\\\/\uD83D\uDE00"}`,
		`{"bad": 01}`,
		`{"unterminated": "abc`,
		`[1,2,3,]`,
		`9117199254740991`,
		`""`,
		``,
		"\xEF\xBB\xBF{\"a\":1}",
		")]}'\n{\"a\":1}",
		"{\"a\":1}\n{\"b\":2}\n",
		"\x1e{\"a\":1}\n\x1e{\"b\":2}\n",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, input string) {
		res := FormatBody(input)
		if res.HTML == "" {
			t.Fatalf("FormatBody(%q) returned empty HTML", input)
		}
		// Plain single-JSON inputs accepted by FormatBody must also satisfy encoding/json.Valid.
		if res.OK && !strings.Contains(res.HTML, `class="jsonv-notice"`) {
			clean := strings.TrimPrefix(input, "\xEF\xBB\xBF")
			if !json.Valid([]byte(clean)) {
				t.Errorf("FormatBody accepted invalid JSON: %q", input)
			}
		}
	})
}

var benchSink Result

func BenchmarkFormatBody(b *testing.B) {
	payload := `{"users":[{"id":9117199254740991,"name":"Alice","url":"https://example.com/alice","active":true,"roles":["admin","dev"],"meta":{"score":99.5,"note":"hello\nworld"}},{"id":9117199254740992,"name":"Bob","url":"https://example.com/bob","active":false,"roles":[],"meta":null}]}`
	var r Result
	for b.Loop() {
		r = FormatBody(payload)
	}
	benchSink = r
}
