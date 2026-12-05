package provider

import (
	"bytes"
	"strings"
	"testing"

	"github.com/crazy-max/diun/v4/internal/model"
	"github.com/crazy-max/diun/v4/pkg/registry"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

func TestValidateImageAssumeImmutableTags(t *testing.T) {
	for _, tt := range []struct {
		name     string
		labels   map[string]string
		defaults *model.Defaults
		want     *bool
		wantErr  bool
	}{
		{
			name: "unset",
		},
		{
			name:     "inherited",
			defaults: &model.Defaults{AssumeImmutableTags: new(true)},
			want:     new(true),
		},
		{
			name:   "enabled",
			labels: map[string]string{"diun.assume_immutable_tags": "true"},
			want:   new(true),
		},
		{
			name:     "explicit false overrides default",
			labels:   map[string]string{"diun.assume_immutable_tags": "false"},
			defaults: &model.Defaults{AssumeImmutableTags: new(true)},
			want:     new(false),
		},
		{
			name:    "invalid",
			labels:  map[string]string{"diun.assume_immutable_tags": "sometimes"},
			wantErr: true,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			image, err := ValidateImage("alpine", nil, tt.labels, true, tt.defaults)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, image.AssumeImmutableTags)
		})
	}
}

func TestValidateImageWatchRepoDeprecation(t *testing.T) {
	tests := []struct {
		name   string
		labels map[string]string
		warn   bool
	}{
		{
			name: "unset",
		},
		{
			name:   "modern option",
			labels: map[string]string{"diun.watch_mode": "semver"},
		},
		{
			name:   "legacy true",
			labels: map[string]string{"diun.watch_repo": "true"},
			warn:   true,
		},
		{
			name:   "legacy false",
			labels: map[string]string{"diun.watch_repo": "false"},
			warn:   true,
		},
		{
			name: "both options",
			labels: map[string]string{
				"diun.watch_repo": "true",
				"diun.watch_mode": "semver",
			},
			warn: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer
			previous := log.Logger
			log.Logger = zerolog.New(&output)
			t.Cleanup(func() { log.Logger = previous })

			_, err := ValidateImage("alpine:3.20.0", nil, tt.labels, true, &model.Defaults{WatchRepo: new(true)})
			require.NoError(t, err)
			require.Equal(t, tt.warn, strings.Contains(output.String(), "is deprecated"))
			if tt.warn {
				require.Contains(t, output.String(), `"level":"warn"`)
				require.Contains(t, output.String(), "diun.watch_mode")
				require.Contains(t, output.String(), `"image":"alpine:3.20.0"`)
			}
		})
	}
}

func TestValidateImageWatchMode(t *testing.T) {
	tests := []struct {
		name     string
		labels   map[string]string
		defaults *model.Defaults
		want     registry.WatchMode
		wantErr  bool
	}{
		{
			name:   "newer label",
			labels: map[string]string{"diun.watch_mode": "semver"},
			want:   registry.WatchModeSemver,
		},
		{
			name:   "prereleases label",
			labels: map[string]string{"diun.watch_mode": "semver+prereleases"},
			want:   registry.WatchModeSemverPrereleases,
		},
		{
			name:     "inherit mode",
			defaults: &model.Defaults{WatchMode: registry.WatchModeSemver},
			want:     registry.WatchModeSemver,
		},
		{
			name:     "legacy label overrides default mode",
			labels:   map[string]string{"diun.watch_repo": "false"},
			defaults: &model.Defaults{WatchMode: registry.WatchModeAll},
			want:     registry.WatchModeTag,
		},
		{
			name:     "new label overrides legacy default",
			labels:   map[string]string{"diun.watch_mode": "semver"},
			defaults: &model.Defaults{WatchRepo: new(true)},
			want:     registry.WatchModeSemver,
		},
		{
			name: "mode wins when both labels exist",
			labels: map[string]string{
				"diun.watch_mode": "tag",
				"diun.watch_repo": "true",
			},
			want: registry.WatchModeTag,
		},
		{
			name:    "invalid mode",
			labels:  map[string]string{"diun.watch_mode": "invalid"},
			wantErr: true,
		},
		{
			name:     "empty mode inherits defaults",
			labels:   map[string]string{"diun.watch_mode": ""},
			defaults: &model.Defaults{WatchMode: registry.WatchModeSemver},
			want:     registry.WatchModeSemver,
		},
		{
			name: "empty mode preserves legacy label",
			labels: map[string]string{
				"diun.watch_mode": "",
				"diun.watch_repo": "true",
			},
			want: registry.WatchModeAll,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := ValidateImage("alpine:3.20.0", nil, tt.labels, true, tt.defaults)
			if tt.wantErr {
				require.ErrorContains(t, err, "unknown watch mode")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, img.WatchMode)
		})
	}
}

func TestValidateImage(t *testing.T) {
	cases := []struct {
		name          string
		image         string
		metadata      map[string]string
		labels        map[string]string
		watchByDef    bool
		defaults      *model.Defaults
		expectedImage model.Image
		expectedErr   error
	}{
		{
			name:       "Test with digest",
			image:      "myimg@sha256:1234567890abcdef",
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg@sha256:1234567890abcdef",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: nil,
		},
		{
			name:          "All excluded by default",
			image:         "myimg",
			expectedImage: model.Image{},
			expectedErr:   nil,
		},
		{
			name:       "Include using watch by default",
			image:      "myimg",
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: nil,
		},
		{
			name:       "Include using diun.enable",
			image:      "myimg",
			watchByDef: false,
			labels: map[string]string{
				"diun.enable": "true",
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: nil,
		},
		{
			name:       "Exclude using diun.enable",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.enable": "false",
			},
			expectedImage: model.Image{},
			expectedErr:   nil,
		},
		{
			name:       "Invalid diun.enable",
			image:      "myimg",
			watchByDef: false,
			labels: map[string]string{
				"diun.enable": "chickens",
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.Errorf(`cannot parse "chickens" value of label diun.enable`),
		},
		{
			name:  "Set regopt",
			image: "myimg",
			labels: map[string]string{
				"diun.regopt": "foo",
			},
			watchByDef: true,
			defaults:   &model.Defaults{},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				RegOpt:    "foo",
			},
			expectedErr: nil,
		},
		{
			name:  "Set empty recopt",
			image: "myimg",
			labels: map[string]string{
				"diun.regopt": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				RegOpt:    "",
			},
			expectedErr: nil,
		},
		{
			name:       "Include using global settings",
			image:      "myimg",
			watchByDef: true,
			defaults: &model.Defaults{
				WatchRepo: new(true),
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeAll,
				WatchRepo: new(true),
			},
			expectedErr: nil,
		},
		{
			name:       "Invalid watch_repo",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.watch_repo": "chickens",
			},
			defaults: &model.Defaults{},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`cannot parse "chickens" value of label diun.watch_repo`),
		},
		{
			name:       "Override default image values with labels (true > false)",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.watch_repo": "false",
			},
			defaults: &model.Defaults{
				WatchRepo: new(true),
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				WatchRepo: new(false),
			},
			expectedErr: nil,
		},
		{
			name:       "Override default image values with labels (false > true): invalid label error",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.watch_repo": "true",
			},
			defaults: &model.Defaults{
				WatchRepo: new(false),
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeAll,
				WatchRepo: new(true),
			},
			expectedErr: nil,
		},
		{
			name:  "Set valid notify_on",
			image: "myimg",
			labels: map[string]string{
				"diun.notify_on": "new",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				NotifyOn:  []model.NotifyOn{model.NotifyOnNew},
			},
			expectedErr: nil,
		},
		{
			name:  "Set valid notify_on (all options)",
			image: "myimg",
			labels: map[string]string{
				"diun.notify_on": "new;update;unchange",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				NotifyOn:  []model.NotifyOn{model.NotifyOnNew, model.NotifyOnUpdate, model.NotifyOnUnchange},
			},
			expectedErr: nil,
		},
		{
			name:       "Set invalid notify_on",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.notify_on": "chickens",
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				NotifyOn:  []model.NotifyOn{},
			},
			expectedErr: errors.New(`unknown notify status "chickens"`),
		},
		{
			name:       "Set empty notify_on",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.notify_on": "",
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: nil,
		},
		{
			name:       "Default notify_on",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				NotifyOn: []model.NotifyOn{model.NotifyOnNew},
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				NotifyOn:  []model.NotifyOn{model.NotifyOnNew},
			},
			expectedErr: nil,
		},
		{
			name:       "Override default notify_on",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.notify_on": "update",
			},
			defaults: &model.Defaults{
				NotifyOn: []model.NotifyOn{model.NotifyOnNew},
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				NotifyOn:  []model.NotifyOn{model.NotifyOnUpdate},
			},
			expectedErr: nil,
		},
		{
			name:  "Set valid sort_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.sort_tags": "semver",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				SortTags:  registry.SortTagSemver,
			},
			expectedErr: nil,
		},
		{
			name:  "Set invalid sort_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.sort_tags": "chickens",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`unknown sort tags type "chickens"`),
		},
		{
			name:  "Set empty sort_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.sort_tags": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: nil,
		},
		{
			name:       "Default sort_tags",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				SortTags: registry.SortTagSemver,
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				SortTags:  registry.SortTagSemver,
			},
			expectedErr: nil,
		},
		{
			name:       "Override default sort_tags",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.sort_tags": "reverse",
			},
			defaults: &model.Defaults{
				SortTags: registry.SortTagSemver,
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				SortTags:  registry.SortTagReverse,
			},
			expectedErr: nil,
		},
		{
			name:  "Set valid max_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.max_tags": "10",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				MaxTags:   10,
			},
			expectedErr: nil,
		},
		{
			name:  "Set invalid max_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.max_tags": "chickens",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`cannot parse "chickens" value of label diun.max_tags`),
		},
		{
			name:  "Set empty max_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.max_tags": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`cannot parse "" value of label diun.max_tags`),
		},
		{
			name:       "Default max_tags",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				MaxTags: 10,
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				MaxTags:   10,
			},
			expectedErr: nil,
		},
		{
			name:       "Override default max_tags",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.max_tags": "11",
			},
			defaults: &model.Defaults{
				MaxTags: 10,
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				MaxTags:   11,
			},
			expectedErr: nil,
		},
		{
			name:  "Set include_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.include_tags": "alpine;ubuntu",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				IncludeTags: []string{"alpine", "ubuntu"},
			},
			expectedErr: nil,
		},
		{
			name:  "Set semver_tag_pattern",
			image: "myimg",
			labels: map[string]string{
				"diun.semver_tag_pattern": `^alpine-v(\d+\.\d+\.\d+)$`,
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:             "myimg",
				WatchMode:        registry.WatchModeTag,
				SemverTagPattern: `^alpine-v(\d+\.\d+\.\d+)$`,
			},
			expectedErr: nil,
		},
		{
			name:       "Default semver_tag_pattern",
			image:      "myimg",
			labels:     map[string]string{},
			watchByDef: true,
			defaults: &model.Defaults{
				SemverTagPattern: `^alpine-v(\d+\.\d+\.\d+)$`,
			},
			expectedImage: model.Image{
				Name:             "myimg",
				WatchMode:        registry.WatchModeTag,
				SemverTagPattern: `^alpine-v(\d+\.\d+\.\d+)$`,
			},
			expectedErr: nil,
		},
		{
			name:  "Set empty include_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.include_tags": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				IncludeTags: []string{""},
			},
			expectedErr: nil,
		},
		{
			name:       "Default include_tags",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				IncludeTags: []string{"alpine"},
			},
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				IncludeTags: []string{"alpine"},
			},
			expectedErr: nil,
		},
		{
			name:       "Override default include_tags",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.include_tags": "ubuntu",
			},
			defaults: &model.Defaults{
				IncludeTags: []string{"alpine"},
			},
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				IncludeTags: []string{"ubuntu"},
			},
			expectedErr: nil,
		},
		{
			name:  "Set exclude_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.exclude_tags": "alpine;ubuntu",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				ExcludeTags: []string{"alpine", "ubuntu"},
			},
			expectedErr: nil,
		},
		{
			name:  "Set empty exclude_tags",
			image: "myimg",
			labels: map[string]string{
				"diun.exclude_tags": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				ExcludeTags: []string{""},
			},
			expectedErr: nil,
		},
		{
			name:       "Default exclude_tags",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				ExcludeTags: []string{"alpine"},
			},
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				ExcludeTags: []string{"alpine"},
			},
			expectedErr: nil,
		},
		{
			name:       "Override default exclude_tags",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.exclude_tags": "ubuntu",
			},
			defaults: &model.Defaults{
				ExcludeTags: []string{"alpine"},
			},
			expectedImage: model.Image{
				Name:        "myimg",
				WatchMode:   registry.WatchModeTag,
				ExcludeTags: []string{"ubuntu"},
			},
			expectedErr: nil,
		},
		{
			name:  "Set hub_tpl",
			image: "myimg",
			labels: map[string]string{
				"diun.hub_tpl": "foo",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				HubTpl:    "foo",
			},
			expectedErr: nil,
		},
		{
			name:  "Set empty hub_tpl",
			image: "myimg",
			labels: map[string]string{
				"diun.hub_tpl": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				HubTpl:    "",
			},
			expectedErr: nil,
		},
		{
			name:  "Set hub_link",
			image: "myimg",
			labels: map[string]string{
				"diun.hub_link": "foo",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				HubLink:   "foo",
			},
			expectedErr: nil,
		},
		{
			name:  "Set empty hub_link",
			image: "myimg",
			labels: map[string]string{
				"diun.hub_link": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				HubLink:   "",
			},
			expectedErr: nil,
		},
		{
			name:  "Set valid platform",
			image: "myimg",
			labels: map[string]string{
				"diun.platform": "linux/arm/v7",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Platform: model.ImagePlatform{
					OS:      "linux",
					Arch:    "arm",
					Variant: "v7",
				},
			},
			expectedErr: nil,
		},
		{
			name:  "Set invalid platform",
			image: "myimg",
			labels: map[string]string{
				"diun.platform": "chickens",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`cannot parse "chickens" platform of label diun.platform`),
		},
		{
			name:  "Set empty platform",
			image: "myimg",
			labels: map[string]string{
				"diun.platform": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Platform:  model.ImagePlatform{},
			},
			expectedErr: errors.New(`cannot parse "" platform of label diun.platform`),
		},
		{
			name:  "Set valid metadata",
			image: "myimg",
			labels: map[string]string{
				"diun.metadata.foo123": "bar",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Metadata: map[string]string{
					"foo123": "bar",
				},
			},
			expectedErr: nil,
		},
		{
			name:  "Set invalid metadata",
			image: "myimg",
			labels: map[string]string{
				"diun.metadata.lots of chickens": "bar",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
			expectedErr: errors.New(`invalid metadata key "lots of chickens"`),
		},
		{
			name:  "Set empty metadata key",
			image: "myimg",
			labels: map[string]string{
				"diun.metadata.": "bar",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
		},
		{
			name:  "Set empty metadata value",
			image: "myimg",
			labels: map[string]string{
				"diun.metadata.foo123": "",
			},
			watchByDef: true,
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
			},
		},
		{
			name:       "Default metadata",
			image:      "myimg",
			watchByDef: true,
			labels:     map[string]string{},
			defaults: &model.Defaults{
				Metadata: map[string]string{
					"foo123": "bar",
				},
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Metadata: map[string]string{
					"foo123": "bar",
				},
			},
			expectedErr: nil,
		},
		{
			name:       "Merge default metadata",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.metadata.biz123": "baz",
			},
			defaults: &model.Defaults{
				Metadata: map[string]string{
					"foo123": "bar",
				},
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Metadata: map[string]string{
					"foo123": "bar",
					"biz123": "baz",
				},
			},
			expectedErr: nil,
		},
		{
			name:       "Override default metadata",
			image:      "myimg",
			watchByDef: true,
			labels: map[string]string{
				"diun.metadata.foo123": "baz",
			},
			defaults: &model.Defaults{
				Metadata: map[string]string{
					"foo123": "bar",
				},
			},
			expectedImage: model.Image{
				Name:      "myimg",
				WatchMode: registry.WatchModeTag,
				Metadata: map[string]string{
					"foo123": "baz",
				},
			},
			expectedErr: nil,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			img, err := ValidateImage(
				tt.image,
				tt.metadata,
				tt.labels,
				tt.watchByDef,
				tt.defaults,
			)
			if tt.expectedErr == nil {
				require.NoError(t, err)
				require.Equal(t, tt.expectedImage, img)
			} else {
				require.ErrorContains(t, err, tt.expectedErr.Error())
			}
		})
	}
}

func TestValidateImageDefaultsMetadataNotShared(t *testing.T) {
	defaults := &model.Defaults{
		Metadata: map[string]string{"env": "prod"},
	}

	first, err := ValidateImage("alpine", nil, map[string]string{
		"diun.metadata.ctn_id": "aaa",
	}, true, defaults)
	require.NoError(t, err)

	second, err := ValidateImage("busybox", nil, map[string]string{
		"diun.metadata.ctn_id": "bbb",
	}, true, defaults)
	require.NoError(t, err)

	// each image keeps its own metadata on top of the defaults
	require.Equal(t, map[string]string{"env": "prod", "ctn_id": "aaa"}, first.Metadata)
	require.Equal(t, map[string]string{"env": "prod", "ctn_id": "bbb"}, second.Metadata)

	// and the defaults themselves stay untouched
	require.Equal(t, map[string]string{"env": "prod"}, defaults.Metadata)
}
