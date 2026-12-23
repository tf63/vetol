package parser

import (
	"slices"
	"testing"
)

func TestNewParser(t *testing.T) {
	p := NewParser()
	if p == nil {
		t.Error("NewParser should not return nil")
	}
}

func TestExtractCommandSequences(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    [][]string
		wantErr bool
	}{
		{
			name:    "simple command",
			command: "ls",
			want:    [][]string{{"ls"}},
			wantErr: false,
		},
		{
			name:    "command with arguments",
			command: "ls -la /tmp",
			want:    [][]string{{"ls", "-la", "/tmp"}},
			wantErr: false,
		},
		{
			name:    "double quoted string",
			command: "echo \"hello\"",
			want:    [][]string{{"echo", "hello"}},
			wantErr: false,
		},
		{
			name:    "single quoted string",
			command: "echo 'world'",
			want:    [][]string{{"echo", "world"}},
			wantErr: false,
		},
		{
			name:    "command substitution",
			command: "echo $(ls -la)",
			want:    [][]string{{"echo"}, {"ls", "-la"}},
			wantErr: false,
		},
		{
			name:    "pipe command",
			command: "ls | grep test",
			want:    [][]string{{"ls"}, {"grep", "test"}},
			wantErr: false,
		},
		{
			name:    "multiple commands with &&",
			command: "ls && cat file.txt",
			want:    [][]string{{"ls"}, {"cat", "file.txt"}},
			wantErr: false,
		},
		{
			name:    "invalid syntax",
			command: "ls (",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "empty string",
			command: "",
			want:    [][]string{},
			wantErr: false,
		},
		{
			name:    "command with mixed quotes",
			command: "echo 'hello' \"world\"",
			want:    [][]string{{"echo", "hello", "world"}},
			wantErr: false,
		},
		{
			name:    "process substitution",
			command: "cat <(ls -la)",
			want:    [][]string{{"cat"}, {"ls", "-la"}},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser()
			got, err := p.ExtractCommandSequences(tt.command)

			if (err != nil) != tt.wantErr {
				t.Errorf("ExtractCommandSequences() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf(
					"ExtractCommandSequences() got %d sequences, want %d",
					len(got),
					len(tt.want),
				)
				return
			}

			for i, seq := range got {
				if !slices.Equal(seq.Commands, tt.want[i]) {
					t.Errorf(
						"ExtractCommandSequences()[%d] got %v, want %v",
						i,
						seq.Commands,
						tt.want[i],
					)
				}
			}
		})
	}
}

func TestExtractCommandSequencesSource(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    []string
	}{
		{
			name:    "quotes, expansions and spacing are preserved",
			command: "ls   -l \"$DIR\" 'a b'",
			want:    []string{"ls   -l \"$DIR\" 'a b'"},
		},
		{
			name:    "chained and nested commands are cut out separately",
			command: "echo $(cat a.txt) && ls | head -n 1",
			want:    []string{"echo $(cat a.txt)", "cat a.txt", "ls", "head -n 1"},
		},
		{
			name:    "assignment is included and redirect is excluded",
			command: "A=1 cat a.txt 2>/dev/null",
			want:    []string{"A=1 cat a.txt"},
		},
		{
			name:    "leading redirect is excluded",
			command: "2>/dev/null cat a.txt",
			want:    []string{"cat a.txt"},
		},
		{
			name:    "redirect between arguments is included",
			command: "cat 2>/dev/null a.txt",
			want:    []string{"cat 2>/dev/null a.txt"},
		},
		{
			name:    "multibyte characters before the command",
			command: "echo 日本語; cat ファイル.txt",
			want:    []string{"echo 日本語", "cat ファイル.txt"},
		},
		{
			name:    "multiline command",
			command: "ls \\\n  -l",
			want:    []string{"ls \\\n  -l"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sequences, err := NewParser().ExtractCommandSequences(tt.command)
			if err != nil {
				t.Fatalf("ExtractCommandSequences() unexpected error: %v", err)
			}

			var got []string
			for _, seq := range sequences {
				got = append(got, seq.Source)
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("ExtractCommandSequences() Source = %q, want %q", got, tt.want)
			}
		})
	}
}
