// Package ffmpeg provides a wrapper around the ffmpeg and ffprobe executables.
package ffmpeg

import "testing"

func TestFFMpegVersion_GreaterThan(t *testing.T) {
	tests := []struct {
		name  string
		this  Version
		other Version
		want  bool
	}{
		{
			"major greater, minor equal, patch equal",
			Version{2, 0, 0},
			Version{1, 0, 0},
			true,
		},
		{
			"major greater, minor less, patch less",
			Version{2, 1, 1},
			Version{1, 0, 0},
			true,
		},
		{
			"major equal, minor greater, patch equal",
			Version{1, 1, 0},
			Version{1, 0, 0},
			true,
		},
		{
			"major equal, minor equal, patch greater",
			Version{1, 0, 1},
			Version{1, 0, 0},
			true,
		},
		{
			"major equal, minor equal, patch equal",
			Version{1, 0, 0},
			Version{1, 0, 0},
			true,
		},
		{
			"major less, minor equal, patch equal",
			Version{1, 0, 0},
			Version{2, 0, 0},
			false,
		},
		{
			"major equal, minor less, patch equal",
			Version{1, 0, 0},
			Version{1, 1, 0},
			false,
		},
		{
			"major equal, minor equal, patch less",
			Version{1, 0, 0},
			Version{1, 0, 1},
			false,
		},
		{
			"major less, minor less, patch less",
			Version{1, 0, 0},
			Version{2, 1, 1},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.this.Gteq(tt.other); got != tt.want {
				t.Errorf("FFMpegVersion.GreaterThan() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFFMpeg_CompatArgs(t *testing.T) {
	in := []string{"-i", "in.mp4", "-fps_mode", "vfr", "out.webm"}
	tests := []struct {
		name     string
		version  Version
		wantFlag string
	}{
		{"ffmpeg 5.0 rewrites to -vsync", Version{5, 0, 3}, "-vsync"},
		{"ffmpeg 5.1 keeps -fps_mode", Version{5, 1, 0}, "-fps_mode"},
		{"ffmpeg 9.0 keeps -fps_mode", Version{9, 0, 0}, "-fps_mode"},
		{"unknown version keeps -fps_mode", Version{}, "-fps_mode"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &FFMpeg{version: tt.version}
			got := f.compatArgs(in)
			if got[2] != tt.wantFlag {
				t.Errorf("compatArgs()[2] = %q, want %q", got[2], tt.wantFlag)
			}
			if in[2] != "-fps_mode" {
				t.Errorf("input slice was mutated: %v", in)
			}
		})
	}
}
