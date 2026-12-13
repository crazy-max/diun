# Defaults configuration

## Overview

Defaults allow specifying default values for any configuration that is
typically set at the image level using labels or annotations depending on the
provider. Image-level values usually replace defaults when set. Metadata values
are merged with defaults, and provider-specific documentation calls out any
other fields that merge instead of replacing defaults.

```yaml
defaults:
  watchMode: tag
  notifyOn:
    - new
    - update
  maxTags: 10
  sortTags: reverse
  semverTagPattern: ""
  includeTags:
    - latest
  excludeTags:
    - dev
  assumeImmutableTags: false
  metadata:
    foo: bar
```

## Configuration

### `watchMode`

Select which image tags to watch. (default `tag`)

| Value                | Behavior                                        |
|----------------------|-------------------------------------------------|
| `tag`                | Watch only the configured tag or digest         |
| `all`                | Watch all repository tags                       |
| `semver`             | Watch newer stable semantic version tags        |
| `semver+prereleases` | Watch newer version tags, including prereleases |

Every mode watches the configured image. Repository tags are sorted and filtered
before `maxTags` is applied. Manifest checks consume
[registry quota](../faq.md#docker-hub-rate-limits).

Semver modes require a full version (`1.5.0` or `v1.5.0`) and select strictly
newer tags. `semverTagPattern` can be used to extract the version from a tag,
for example acme-v1.2.3 may be extracted with ^acme-v(\d+\.\d+\.\d+)$. Docker
variant suffixes such as `-alpine` are interpreted as prereleases; use `semver+prereleases`
and tag filters for these images. An invalid or missing version logs an error and
skips repository tags.

Per-image watch modes override defaults.

!!! example "Config file"
    ```yaml
    defaults:
      watchMode: tag
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_WATCHMODE=tag`

### `notifyOn`

List of image statuses that trigger notifications. (default `new,update`)

* `new`: The image is not yet recorded in Diun's database.
* `update`: The image on the registry has changed since the previous scan.
* `unchange`: The image on the registry has not changed since the previous scan.

!!! example "Config file"
    ```yaml
    defaults:
      notifyOn:
        - new
        - update
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_NOTIFYON=new,update`

### `maxTags`

Maximum number of tags to watch. `0` means all of them. (default `0`)

!!! warning
    Only applies when watching repository tags.

!!! example "Config file"
    ```yaml
    defaults:
      maxTags: 10
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_MAXTAGS=10`

### `sortTags`

[Sort tags method](../faq.md#tags-sorting-when-using-watch_mode). Can be one of
`default`, `reverse`, `semver`, `lexicographical`. (default `reverse`)

!!! warning
    Only applies when watching repository tags.

!!! example "Config file"
    ```yaml
    defaults:
      sortTags: reverse
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_SORTTAGS=reverse`

### `semverTagPattern`

Regular expression used to extract the semantic version from the configured tag
and tags returned by the registry. It must contain exactly one capture group,
and the captured value must be a full semantic version with an optional leading
`v`. If empty (the default) the entire tag must itself be a valid full semantic
version. Prefixes such as `acme-v` are not removed automatically. Only
applies to `semver` and `semver+prereleases` watch modes.

!!! example "Config file"
    ```yaml
    defaults:
      semverTagPattern: ^acme-v(\d+\.\d+\.\d+)$
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_SEMVERTAGPATTERN=^acme-v(\d+\.\d+\.\d+)$`

### `includeTags`

List of regular expressions to include tags. Can be useful when watching
repository tags.

!!! example "Config file"
    ```yaml
    defaults:
      includeTags:
        - ^\d+\.\d+\.\d+$
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_INCLUDETAGS=^\d+\.\d+\.\d+$`

### `excludeTags`

List of regular expressions to exclude tags. Can be useful when watching
repository tags.

The [file provider](../providers/file.md) merges image-level `exclude_tags`
with these defaults. Default patterns come first, followed by image patterns,
with duplicates removed. Image-level `include_tags` still replace defaults.

!!! example "Config file"
    ```yaml
    defaults:
      excludeTags:
        - dev
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_EXCLUDETAGS=dev`

### `assumeImmutableTags`

Assume tags never change after their first successful scan (default `false`).
Images already recorded in Diun's database are skipped without checking their
remote digest or updating their stored manifest. New images are still fetched
and validated normally, with complete metadata available to notifications.

Use this for immutable release tags when you only want to discover new tags.
Combine it with `watchMode: all`, `semver`, or `semver+prereleases` to discover
tags. Repository tag listing still occurs. With `watchMode: tag`, the selected
image is checked only until it is successfully recorded.

Republished tags, deleted images, and platform changes are not detected while
this option is enabled. Known images count as skipped, not unchanged, and do
not trigger notifications or set the update-available metric. `notifyOn` and
`firstCheckNotif` still control notifications for newly discovered images.
Disabling this option resumes checks against the last stored digest.

!!! example "Config file"
    ```yaml
    defaults:
      watchMode: semver
      assumeImmutableTags: true
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_ASSUMEIMMUTABLETAGS=true`

### `metadata`

Additional metadata that can be used in [notification template](../faq.md#notification-template)

!!! example "Config file"
    ```yaml
    defaults:
      metadata:
        foo: bar
    ```

!!! abstract "Environment variables"
    * `DIUN_DEFAULTS_METADATA_FOO=bar`
