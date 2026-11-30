#!/bin/sh
# Stage Microsoft ONNX Runtime's CPU libraries from its official NuGet package.
set -eu

assets_dir=${1:?usage: stage-runtime.sh ASSETS_DIR GOOS_GOARCH...}
shift
[ "$#" -gt 0 ] || { echo 'specify at least one runtime platform' >&2; exit 1; }

# onnxruntime-purego uses ORT API v23. Keep the pinned checksum and version
# together. An explicit ORT_VERSION can still be used for development builds.
version=${ORT_VERSION:-1.23.0}
expected=${ORT_SHA256:-}
if [ "$version" = 1.23.0 ]; then
    expected=cadbf21358de4b6002eddce08329465071271d52bb1483779f6f09670af281fc
fi

scratch=
trap 'if [ -n "$scratch" ]; then rm -rf "$scratch"; fi' EXIT
trap 'exit 1' HUP INT TERM

for platform do
    case "$platform" in
        darwin_arm64) rid=osx-arm64; library=libonnxruntime.dylib ;;
        darwin_amd64) rid=osx-x64; library=libonnxruntime.dylib ;;
        linux_arm64)  rid=linux-arm64; library=libonnxruntime.so ;;
        linux_amd64)  rid=linux-x64; library=libonnxruntime.so ;;
        *) echo "unsupported ONNX Runtime platform: $platform" >&2; exit 1 ;;
    esac
    target="$assets_dir/$platform/$library"
    if [ -s "$target" ]; then
        echo "  keep $target"
        continue
    fi
    if [ -z "$scratch" ]; then
        mkdir -p "$assets_dir"
        scratch=$(mktemp -d "$assets_dir/.onnxruntime.XXXXXX")
        archive="$scratch/onnxruntime.nupkg"
        package=microsoft.ml.onnxruntime
        echo "  fetch Microsoft.ML.OnnxRuntime $version from NuGet"
        curl --fail --silent --show-error --location --retry 3 \
            "https://api.nuget.org/v3-flatcontainer/$package/$version/$package.$version.nupkg" \
            --output "$archive"
        if [ -n "$expected" ]; then
            if command -v sha256sum >/dev/null 2>&1; then
                actual=$(sha256sum "$archive")
            else
                actual=$(shasum -a 256 "$archive")
            fi
            [ "${actual%% *}" = "$expected" ] || { echo 'ONNX Runtime package checksum mismatch' >&2; exit 1; }
        fi
    fi
    unzip -p "$archive" "runtimes/$rid/native/$library" > "$scratch/$library"
    test -s "$scratch/$library"
    mkdir -p "$assets_dir/$platform"
    mv "$scratch/$library" "$target"
    echo "  staged $target"
done
