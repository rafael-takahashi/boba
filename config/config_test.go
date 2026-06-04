package config

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Config
		wantErr bool
	}{
		{
			name: "full config",
			in:   "calories = 2200\nprotein = 120\ncarbs = 270\nfat = 70\nfdc_api_key = abc123\n",
			want: Config{Calories: 22000, Protein: 1200, Carbs: 2700, Fat: 700, FdcApiKey: "abc123"},
		},
		{
			name: "comments and blank lines ignored",
			in:   "# my macros\n\ncalories = 2200\n\n# protein target\nprotein = 120\ncarbs = 270\nfat = 70\n",
			want: Config{Calories: 22000, Protein: 1200, Carbs: 2700, Fat: 700},
		},
		{
			name: "decimal values accepted (one place)",
			in:   "calories = 2200.5\nprotein = 120\ncarbs = 270.3\nfat = 70\n",
			want: Config{Calories: 22005, Protein: 1200, Carbs: 2703, Fat: 700},
		},
		{
			name: "whitespace around key and value trimmed",
			in:   "calories   =   2200\nprotein=120\ncarbs = 270\nfat =70\n",
			want: Config{Calories: 22000, Protein: 1200, Carbs: 2700, Fat: 700},
		},
		{
			name: "fdc_api_key is optional",
			in:   "calories = 2200\nprotein = 120\ncarbs = 270\nfat = 70\n",
			want: Config{Calories: 22000, Protein: 1200, Carbs: 2700, Fat: 700},
		},
		{
			name: "duplicate key last wins",
			in:   "calories = 2200\ncalories = 1800\nprotein = 120\ncarbs = 270\nfat = 70\n",
			want: Config{Calories: 18000, Protein: 1200, Carbs: 2700, Fat: 700},
		},

		{name: "missing required key", in: "calories = 2200\nprotein = 120\ncarbs = 270\n", wantErr: true},
		{name: "empty input", in: "", wantErr: true},
		{name: "unknown key", in: "calories = 2200\nprotein = 120\ncarbs = 270\nfat = 70\nsnacks = 5\n", wantErr: true},
		{name: "line without equals", in: "calories = 2200\nprotein 120\n", wantErr: true},
		{name: "bad numeric value surfaces parse error", in: "calories = abc\nprotein = 120\ncarbs = 270\nfat = 70\n", wantErr: true},
		{name: "negative value rejected by units", in: "calories = -5\nprotein = 120\ncarbs = 270\nfat = 70\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parse(strings.NewReader(tt.in))
			if (err != nil) != tt.wantErr {
				t.Fatalf("parse() err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadCreatesDefaultsWhenMissing(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg != defaultConfig() {
		t.Errorf("Load on missing file = %+v, want defaults %+v", cfg, defaultConfig())
	}

	again, err := Load()
	if err != nil {
		t.Fatalf("second Load: %v", err)
	}
	if again != defaultConfig() {
		t.Errorf("reload = %+v, want defaults %+v", again, defaultConfig())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	want := Config{Calories: 18005, Protein: 1505, Carbs: 2000, Fat: 555, FdcApiKey: "key-xyz"}
	if err := Save(want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Errorf("round trip = %+v, want %+v", got, want)
	}
}
