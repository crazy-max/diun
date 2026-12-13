# Registry options configuration

## Overview

Registry options are used to authenticate against a registry during the
analysis of an image:

```yaml
regopts:
  - name: "myregistry"
    auth:
      static:
        username: fii
        password: bor
    timeout: 30s
  - name: "docker.io/crazymax/"
    selector: image
    auth:
      static:
        usernameFile: /run/secrets/username
        passwordFile: /run/secrets/password
  - name: "docker.io/"
    selector: image
    auth:
      static:
        username: foo
        password: bar
```

* `myregistry` will be used as a `name` selector (default) if referenced by its [name](#name).
* `docker.io/crazymax/` matches first for images in the `crazymax` namespace.
* `docker.io/` supplies credentials for other Docker Hub images.

When you configure `auth.static`, each scan must resolve a nonempty username
and password. An empty or unreadable secret file used by the scan causes the
registry check to fail.

When no explicit registry credentials are configured, Diun uses Docker
credential discovery. In Docker's `config.json`, Diun reads `auths` entries and
uses the per-registry helpers listed in `credHelpers`. The global `credsStore`
field does not select a default helper for Diun.

## Configuration

### `name`

Unique name for registry options. This name can be used through `diun.regopt`
[Docker](../providers/docker.md#docker-labels) / [Containerd](../providers/containerd.md#containerd-labels) / [Swarm](../providers/swarm.md#docker-labels)
label or [Kubernetes](../providers/kubernetes.md#kubernetes-annotations) / [Nomad](../providers/nomad.md#nomad-annotations)
annotation and also as `regopt` for the [Dockerfile](../providers/dockerfile.md)
and [File](../providers/file.md) providers.

!!! warning
    * **Required**
    * Must be **unique**

!!! example "Config file"
    ```yaml
    regopts:
      - name: "myregistry"
    ```

!!! abstract "Environment variables"
    * `DIUN_REGOPTS_<KEY>_NAME`

### `selector`

What kind of selector to use to retrieve registry options. (default `name`)

!!! warning
    * Accepted values are `name` or `image`

* `name` selector is the default value and will retrieve this registry options only if it's referenced by its [name](#name).
* `image` matches a prefix of the full image name. Diun uses the first match,
  so list more specific prefixes first. End a registry or namespace prefix
  with `/` to match that exact registry or namespace.

!!! example "Config file"
    ```yaml
    regopts:
      - name: "myregistry"
        selector: name
    ```

!!! abstract "Environment variables"
    * `DIUN_REGOPTS_<KEY>_SELECTOR`

### `auth.static`

Configure both a username source (`username` or `usernameFile`) and a password
source (`password` or `passwordFile`). Diun requires both sources at startup.
Diun validates every configured secret-file path at startup. During each scan,
`username` takes precedence over `usernameFile`, and `password` takes precedence
over `passwordFile`. Diun reads the files it needs on each scan, so the next
scan picks up rotated credentials.

```yaml
regopts:
  - name: myregistry
    auth:
      static:
        username: foo
        passwordFile: /run/secrets/registry-password
```

Environment variables:

* `DIUN_REGOPTS_<KEY>_AUTH_STATIC_USERNAME`
* `DIUN_REGOPTS_<KEY>_AUTH_STATIC_USERNAMEFILE`
* `DIUN_REGOPTS_<KEY>_AUTH_STATIC_PASSWORD`
* `DIUN_REGOPTS_<KEY>_AUTH_STATIC_PASSWORDFILE`

### `timeout`

Timeout is the maximum amount of time for the TCP connection to establish. (default `0` ; no timeout)

!!! example "Config file"
    ```yaml
    regopts:
      - name: "myregistry"
        timeout: 30s
    ```

!!! abstract "Environment variables"
    * `DIUN_REGOPTS_<KEY>_TIMEOUT`

### `insecureTLS`

Allow contacting docker registry over HTTP, or HTTPS with failed TLS verification. (default `false`)

!!! example "Config file"
    ```yaml
    regopts:
      - name: "myregistry"
        insecureTLS: false
    ```

!!! abstract "Environment variables"
    * `DIUN_REGOPTS_<KEY>_INSECURETLS`
