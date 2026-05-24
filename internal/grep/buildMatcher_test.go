package grep

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildMatcherFixed(t *testing.T) {
	tests := []struct {
		name       string
		flags      Flags
		pattern    string
		line       string
		wantResult bool
	}{
		{
			name:       "finds substring",
			flags:      Flags{Fixed: true},
			pattern:    "abc",
			line:       "xxabcxx",
			wantResult: true,
		},
		{
			name:       "does not find missing substring",
			flags:      Flags{Fixed: true},
			pattern:    "abc",
			line:       "xxabxx",
			wantResult: false,
		},
		{
			name:       "case sensitive by default",
			flags:      Flags{Fixed: true},
			pattern:    "abc",
			line:       "ABC",
			wantResult: false,
		},
		{
			name:       "dot is treated literally",
			flags:      Flags{Fixed: true},
			pattern:    "a.c",
			line:       "xxa.cyy",
			wantResult: true,
		},
		{
			name:       "dot is not regexp in fixed mode",
			flags:      Flags{Fixed: true},
			pattern:    "a.c",
			line:       "xxabcyy",
			wantResult: false,
		},
		{
			name:       "ignore case fixed lowercase",
			flags:      Flags{Fixed: true, IgnoreCase: true},
			pattern:    "AbC",
			line:       "xxabcxx",
			wantResult: true,
		},
		{
			name:       "ignore case fixed uppercase",
			flags:      Flags{Fixed: true, IgnoreCase: true},
			pattern:    "AbC",
			line:       "xxABCxx",
			wantResult: true,
		},
		{
			name:       "ignore case fixed mixed",
			flags:      Flags{Fixed: true, IgnoreCase: true},
			pattern:    "AbC",
			line:       "xxaBcxx",
			wantResult: true,
		},
		{
			name:       "invert fixed match",
			flags:      Flags{Fixed: true, Invert: true},
			pattern:    "abc",
			line:       "xxabcxx",
			wantResult: false,
		},
		{
			name:       "invert fixed no match",
			flags:      Flags{Fixed: true, Invert: true},
			pattern:    "abc",
			line:       "xxabxx",
			wantResult: true,
		},
		{
			name:       "invalid regexp is allowed in fixed mode",
			flags:      Flags{Fixed: true},
			pattern:    "(",
			line:       "text with ( bracket",
			wantResult: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matcher, err := BuildMatcher(tt.flags, tt.pattern)
			require.NoError(t, err)

			assert.Equal(t, tt.wantResult, matcher(tt.line))
		})
	}
}

func TestBuildMatcherRegexp(t *testing.T) {
	tests := []struct {
		name       string
		flags      Flags
		pattern    string
		line       string
		wantResult bool
	}{
		{
			name:       "dot matches any character",
			flags:      Flags{},
			pattern:    "a.c",
			line:       "abc",
			wantResult: true,
		},
		{
			name:       "dot matches another character",
			flags:      Flags{},
			pattern:    "a.c",
			line:       "aXc",
			wantResult: true,
		},
		{
			name:       "regexp does not match",
			flags:      Flags{},
			pattern:    "a.c",
			line:       "ac",
			wantResult: false,
		},
		{
			name:       "ignore case regexp uppercase",
			flags:      Flags{IgnoreCase: true},
			pattern:    "курс",
			line:       "КУРС",
			wantResult: true,
		},
		{
			name:       "ignore case regexp lowercase",
			flags:      Flags{IgnoreCase: true},
			pattern:    "курс",
			line:       "курс",
			wantResult: true,
		},
		{
			name:       "ignore case regexp mixed",
			flags:      Flags{IgnoreCase: true},
			pattern:    "курс",
			line:       "КуРс",
			wantResult: true,
		},
		{
			name:       "ignore case regexp no match",
			flags:      Flags{IgnoreCase: true},
			pattern:    "курс",
			line:       "другое",
			wantResult: false,
		},
		{
			name:       "invert regexp match",
			flags:      Flags{Invert: true},
			pattern:    "abc",
			line:       "xxabcxx",
			wantResult: false,
		},
		{
			name:       "invert regexp no match",
			flags:      Flags{Invert: true},
			pattern:    "abc",
			line:       "zzz",
			wantResult: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matcher, err := BuildMatcher(tt.flags, tt.pattern)
			require.NoError(t, err)

			assert.Equal(t, tt.wantResult, matcher(tt.line))
		})
	}
}

func TestBuildMatcherInvalidPattern(t *testing.T) {
	_, err := BuildMatcher(Flags{}, "(")

	assert.Error(t, err)
}
