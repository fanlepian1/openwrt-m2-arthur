#!/bin/bash
# SPDX-License-Identifier: MIT

set -euo pipefail

config_dir="$(dirname "${BASH_SOURCE[0]}")/../Config"
mapfile -t required < <(sed -n 's/^CONFIG_PACKAGE_\(.*\)=y$/\1/p' "$config_dir/UA3F.txt")
test "${#required[@]}" -gt 0
required+=(luci-app-giwifi)
missing=0

if [[ "$1" == .config ]]; then
	for package in "${required[@]}"; do
		if ! grep -Fxq "CONFIG_PACKAGE_$package=y" "$1"; then
			printf '%s is missing from %s\n' "$package" "$1" >&2
			missing=1
		fi
	done
else
	shopt -s nullglob
	mapfile -t devices < <(sed -n 's/^CONFIG_TARGET_DEVICE_.*_DEVICE_\(.*\)=y$/\1/p' "$config_dir/$WRT_CONFIG.txt")
	test "${#devices[@]}" -gt 0
	scratch=$(mktemp -d)
	trap 'rm -rf -- "$scratch"' EXIT
	host_bin="$PWD/staging_dir/host/bin"
	for device in "${devices[@]}"; do
		images=("$1"/*-"$device"-squashfs-sysupgrade.bin)
		if (( ${#images[@]} != 1 )); then
			printf 'Expected one SquashFS sysupgrade image for %s\n' "$device" >&2
			missing=1
			continue
		fi

		# The build's default manifest describes the shared rootfs. Read each device's image.
		image=${images[0]}
		manifest=${image%-squashfs-sysupgrade.bin}.manifest
		root="$scratch/$device"
		tar -xOf "$image" --wildcards 'sysupgrade-*/root' > "$scratch/root.squashfs"
		if grep -Fxq 'CONFIG_USE_APK=y' .config; then
			database=lib/apk/db/installed
			"$host_bin/unsquashfs4" -no-progress -d "$root" "$scratch/root.squashfs" "$database" etc/config/ua3f
			test -s "$root/$database"
			# OpenWrt's installed database stores names and versions on P: and V: lines.
			awk '/^P:/ { name = substr($0, 3) } /^V:/ && name != "" {
				print name " - " substr($0, 3)
				name = ""
			}' "$root/$database" | LC_ALL=C sort > "$manifest"
		else
			database=usr/lib/opkg/status
			"$host_bin/unsquashfs4" -no-progress -d "$root" "$scratch/root.squashfs" "$database" etc/config/ua3f
			test -s "$root/$database"
			"$host_bin/opkg" --offline-root "$root" --add-dest root:/ list-installed > "$manifest"
		fi
		if ! cmp -s "$config_dir/UA3F-default.conf" "$root/etc/config/ua3f"; then
			printf 'UA3F defaults in %s do not match the router configuration\n' "$image" >&2
			missing=1
		fi
		for package in "${required[@]}"; do
			if ! awk -v package="$package" '$1 == package { found = 1 } END { exit !found }' "$manifest"; then
				printf '%s is missing from %s\n' "$package" "$manifest" >&2
				missing=1
			fi
		done
		printf 'Checked UA3F and GIWIFI packages in %s\n' "$manifest"
	done
fi

exit "$missing"
