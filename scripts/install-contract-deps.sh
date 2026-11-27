#!/usr/bin/env bash
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
lib="$root/contracts/lib"
manifests="$root/contracts/upstream-manifests"
mkdir -p -- "$lib"

fail() {
    printf '%s\n' "$*" >&2
    exit 1
}

validate_relpath() {
    local path=$1
    [[ $path =~ ^[A-Za-z0-9._/-]+$ ]] || return 1
    [[ $path != /* && $path != */ && $path != *//* ]] || return 1

    local parts part
    local IFS=/
    read -r -a parts <<< "$path"
    for part in "${parts[@]}"; do
        [[ -n $part && $part != . && $part != .. ]] || return 1
    done
}

# A manifest line is '<sha256>  <relative-path>'. Verification is exact in both directions:
# every listed file must match its digest, and no unlisted regular file or symlink may exist
# (apart from the installer-owned .upstream-revision marker). This check runs even when the
# pinned-revision fast path is taken, so local edits cannot hide behind a correct marker.
verify_manifest() {
    local target=$1 manifest=$2 name=$3
    [[ -d $target ]] || fail "Cannot verify missing dependency directory: $target"
    if [[ -n $(find "$target" -type l -print -quit) ]]; then
        fail "Dependency $name contains a symlink: $target"
    fi

    local expected actual expected_files actual_files line_hash relpath extra
    expected_files=$(mktemp)
    actual_files=$(mktemp)
    while read -r line_hash relpath extra || [[ -n ${line_hash:-} ]]; do
        line_hash=${line_hash%$'\r'}
        relpath=${relpath%$'\r'}
        extra=${extra%$'\r'}
        case "$line_hash" in
            ''|\#*) continue ;;
        esac
        [[ -z ${extra:-} ]] || fail "Unexpected extra field in $manifest: $relpath"
        [[ $line_hash =~ ^[0-9a-f]{64}$ ]] || fail "Invalid sha256 in $manifest for $relpath"
        if ! validate_relpath "$relpath"; then
            rm -f -- "$expected_files" "$actual_files"
            fail "Unsafe path in $manifest: $relpath"
        fi
        if [[ ! -f "$target/$relpath" ]]; then
            rm -f -- "$expected_files" "$actual_files"
            fail "Manifest path missing from $name: $relpath"
        fi
        actual=$(sha256sum -- "$target/$relpath")
        actual=${actual%% *}
        if [[ $actual != "$line_hash" ]]; then
            rm -f -- "$expected_files" "$actual_files"
            fail "sha256 mismatch for $name/$relpath"
        fi
        printf '%s\n' "$relpath" >> "$expected_files"
    done < "$manifest"
    sort -o "$expected_files" "$expected_files"
    (cd "$target" && find . -type f ! -name .upstream-revision -printf '%P\n' | sort) > "$actual_files"
    if ! cmp --silent "$expected_files" "$actual_files"; then
        printf 'Manifest file inventory mismatch for %s. Expected/actual diff:\n' "$name" >&2
        diff -u "$expected_files" "$actual_files" >&2 || true
        rm -f -- "$expected_files" "$actual_files"
        fail "Dependency $name does not exactly match $manifest"
    fi
    rm -f -- "$expected_files" "$actual_files"
}

while read -r name repository revision subpath extra; do
    name=${name%$'\r'}
    repository=${repository%$'\r'}
    revision=${revision%$'\r'}
    subpath=${subpath%$'\r'}
    extra=${extra%$'\r'}
    case "$name" in
        ''|\#*) continue ;;
    esac
    [[ -z ${extra:-} ]] || fail "Unexpected extra field in upstream.lock entry for $name."
    [[ $name =~ ^[A-Za-z0-9._-]+$ ]] || fail "Unsafe upstream name: $name"
    [[ $revision =~ ^[0-9a-fA-F]{40}$ ]] || fail "Upstream revision for $name must be a 40-character hex commit: $revision"

    target="$lib/$name"
    marker="$target/.upstream-revision"
    manifest="$manifests/$name.txt"
    if [[ -f "$marker" && $(<"$marker") == "$revision" ]]; then
        if [[ -f $manifest ]]; then
            verify_manifest "$target" "$manifest" "$name"
        fi
        continue
    fi
    if [[ -e "$target" || -L "$target" ]]; then
        printf 'Refusing to replace %s; move it aside before installing %s.\n' "$target" "$revision" >&2
        exit 1
    fi

    slug=${repository#https://github.com/}
    slug=${slug%.git}
    [[ $slug != "$repository" && $slug == */* ]] || fail "Unsupported repository URL for $name: $repository"
    repo_name=${slug##*/}
    archive_root="$repo_name-$revision"

    strip_components=1
    tar_match=()
    if [[ -n ${subpath:-} ]]; then
        validate_relpath "$subpath" || fail "Unsafe extraction subpath for $name: $subpath"
        local_subpath_parts=()
        IFS=/ read -r -a local_subpath_parts <<< "$subpath"
        strip_components=$((1 + ${#local_subpath_parts[@]}))
        tar_match=(--wildcards "$archive_root/$subpath/*")
    fi

    stage=$(mktemp -d "$lib/.$name.XXXXXXXX")
    archive=$(mktemp "$lib/.$name.archive.XXXXXXXX")
    printf 'Installing %s at %s\n' "$name" "$revision"
    if ! curl --http1.1 --fail --silent --show-error --location --retry 5 --retry-all-errors \
        --connect-timeout 20 --max-time 300 \
        --output "$archive" "https://codeload.github.com/$slug/tar.gz/$revision"; then
        rm -f -- "$archive"
        rm -rf -- "$stage"
        fail "Download failed for $name at $revision."
    fi
    if ! tar --extract --gzip --file="$archive" --directory "$stage" \
        --strip-components="$strip_components" --no-same-owner --no-same-permissions \
        "${tar_match[@]}"; then
        rm -f -- "$archive"
        rm -rf -- "$stage"
        fail "Extraction failed for $name at $revision."
    fi
    rm -f -- "$archive"

    if [[ -z $(find "$stage" -mindepth 1 -print -quit) ]]; then
        rm -rf -- "$stage"
        fail "Extraction produced no files for $name at $revision."
    fi

    if [[ -f $manifest ]]; then
        pruned=$(mktemp -d "$lib/.$name.pruned.XXXXXXXX")
        kept=0
        while read -r line_hash relpath line_extra || [[ -n ${line_hash:-} ]]; do
            line_hash=${line_hash%$'\r'}
            relpath=${relpath%$'\r'}
            line_extra=${line_extra%$'\r'}
            case "$line_hash" in
                ''|\#*) continue ;;
            esac
            [[ -z ${line_extra:-} ]] || fail "Unexpected extra field in $manifest: $relpath"
            [[ $line_hash =~ ^[0-9a-f]{64}$ ]] || fail "Invalid sha256 in $manifest for $relpath"
            if ! validate_relpath "$relpath"; then
                rm -rf -- "$stage" "$pruned"
                fail "Unsafe path in $manifest: $relpath"
            fi
            if [[ ! -f "$stage/$relpath" ]]; then
                rm -rf -- "$stage" "$pruned"
                fail "Manifest path missing from $name extraction: $relpath"
            fi
            mkdir -p -- "$pruned/$(dirname -- "$relpath")"
            mv -- "$stage/$relpath" "$pruned/$relpath"
            kept=1
        done < "$manifest"
        if ((kept == 0)); then
            rm -rf -- "$stage" "$pruned"
            fail "Manifest keeps no files for $name: $manifest"
        fi
        rm -rf -- "$stage"
        mv --no-target-directory -- "$pruned" "$stage"
        verify_manifest "$stage" "$manifest" "$name"
    fi

    printf '%s\n' "$revision" > "$stage/.upstream-revision"
    mv --no-clobber --no-target-directory -- "$stage" "$target"
done < "$root/contracts/upstream.lock"
