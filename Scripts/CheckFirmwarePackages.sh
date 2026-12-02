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
	for device in "${devices[@]}"; do
		manifests=("$1"/*-"$device".manifest)
		images=("$1"/*-"$device"-*-sysupgrade.bin)
		if (( ${#manifests[@]} != 1 || ${#images[@]} == 0 )); then
			printf '%s is missing its firmware image or package manifest\n' "$device" >&2
			missing=1
			continue
		fi
		for package in "${required[@]}"; do
			if ! awk -v package="$package" '$1 == package { found = 1 } END { exit !found }' "${manifests[0]}"; then
				printf '%s is missing from %s\n' "$package" "${manifests[0]}" >&2
				missing=1
			fi
		done
		printf 'Checked UA3F and GIWIFI packages in %s\n' "${manifests[0]}"
	done
fi

exit "$missing"
