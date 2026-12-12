# Ory Kratos, with updated dependencies

This is [Ory Kratos](https://github.com/ory/kratos) with updated dependencies.
Nothing else is changed. For what Kratos is and how to use it, read the
[upstream README](https://github.com/ory/kratos#readme).

## Docker image

```sh
docker pull ghcr.io/luzilla/ory-kratos:v26.2.0-luzilla.1
```

Tags are `v<upstream version>-luzilla.<n>`, see the
[releases](https://github.com/Luzilla/ory-kratos/releases). The image is built
for linux/amd64 and linux/arm64, without SQLite support.

## Verify

Verify the images and artifacts the GitHub CLI:

```sh
# image
gh attestation verify --repo Luzilla/ory-kratos \
  oci://ghcr.io/luzilla/ory-kratos:v26.2.0-luzilla.1

# file from the release page
gh attestation verify --repo Luzilla/ory-kratos \
  kratos_26.2.0-luzilla.1_linux_amd64.tar.gz
```

## Support

If you want to support this effort, you can
[sponsor me](https://github.com/sponsors/till).

How the fork is maintained: [docs/luzilla](docs/luzilla/README.md).
