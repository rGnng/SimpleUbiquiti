#!/bin/sh
set -eu

PKG_VER="${PKG_VER:-1.0.2-1}"
TARGET_ARCH="${1:-x86_64}"
GOARCH="${2:-amd64}"

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/build"
WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT

mkdir -p "$OUT_DIR"

tar_root_czf() {
	local base_dir="$1"
	local out_tar="$2"
	shift 2
	if tar --version 2>/dev/null | grep -qi "GNU tar"; then
		tar --format=ustar --owner=0 --group=0 --numeric-owner -C "$base_dir" -czf "$out_tar" "$@"
	else
		COPYFILE_DISABLE=1 tar --format ustar --uid 0 --gid 0 --uname root --gname root -C "$base_dir" -czf "$out_tar" "$@"
	fi
}

build_ipk() {
	local data_dir="$1"
	local ctrl_dir="$2"
	local out_file="$3"
	local stage="${WORK_DIR}/stage_$(basename "$out_file")"
	mkdir -p "$stage"
	printf "2.0\n" > "${stage}/debian-binary"
	tar_root_czf "${data_dir}" "${stage}/data.tar.gz" .
	tar_root_czf "${ctrl_dir}" "${stage}/control.tar.gz" .
	tar_root_czf "${stage}" "${out_file}" ./debian-binary ./control.tar.gz ./data.tar.gz
	ls -lh "${out_file}"
}

# ---------------------------------------------------------------------------
# 1. Backend binary package: simpleubiquiti_<ver>_<arch>.ipk
# ---------------------------------------------------------------------------
echo "==> Cross-compiling simpleubiquiti for linux/${GOARCH} (${TARGET_ARCH})..."
(
	cd "$ROOT_DIR/controller/backend"
	CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" GOARM="${GOARM:-}" GOMIPS="${GOMIPS:-}" \
		go build -trimpath -ldflags="-s -w" \
		-o "${WORK_DIR}/simpleubiquiti" ./cmd/simpleubiquiti
)

BIN_DATA="${WORK_DIR}/bin_data"
BIN_CTRL="${WORK_DIR}/bin_ctrl"
mkdir -p "${BIN_DATA}/usr/bin" "${BIN_DATA}/etc/config" "${BIN_DATA}/etc/init.d" "${BIN_DATA}/usr/libexec/rpcd" "${BIN_CTRL}"

cp "${WORK_DIR}/simpleubiquiti" "${BIN_DATA}/usr/bin/simpleubiquiti"
cp "${ROOT_DIR}/openwrt/files/etc/config/simpleubiquiti" "${BIN_DATA}/etc/config/simpleubiquiti"
cp "${ROOT_DIR}/openwrt/files/etc/init.d/simpleubiquiti" "${BIN_DATA}/etc/init.d/simpleubiquiti"
cp "${ROOT_DIR}/openwrt/files/usr/libexec/rpcd/simpleubiquiti" "${BIN_DATA}/usr/libexec/rpcd/simpleubiquiti"

chmod 0755 "${BIN_DATA}/usr/bin/simpleubiquiti" "${BIN_DATA}/etc/init.d/simpleubiquiti" "${BIN_DATA}/usr/libexec/rpcd/simpleubiquiti"
chmod 0600 "${BIN_DATA}/etc/config/simpleubiquiti"

BIN_SIZE="$(du -sk "$BIN_DATA" | awk '{print $1}')"
cat > "${BIN_CTRL}/control" <<EOF
Package: simpleubiquiti
Version: ${PKG_VER}
Depends: rpcd
Section: net
Architecture: ${TARGET_ARCH}
Installed-Size: ${BIN_SIZE}
Description: Lightweight local UniFi controller daemon
EOF

cat > "${BIN_CTRL}/conffiles" <<EOF
/etc/config/simpleubiquiti
EOF

cat > "${BIN_CTRL}/postinst" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
mkdir -p /etc/simpleubiquiti /tmp/simpleubiquiti/firmware
chmod 0700 /etc/simpleubiquiti
[ -f /etc/config/simpleubiquiti ] && chown root:root /etc/config/simpleubiquiti && chmod 0600 /etc/config/simpleubiquiti
[ -f /etc/simpleubiquiti/state.json ] && chown root:root /etc/simpleubiquiti/state.json && chmod 0600 /etc/simpleubiquiti/state.json
chmod 0755 /usr/bin/simpleubiquiti /etc/init.d/simpleubiquiti /usr/libexec/rpcd/simpleubiquiti
/etc/init.d/rpcd restart >/dev/null 2>&1 || true
/etc/init.d/simpleubiquiti enable >/dev/null 2>&1 || true
/etc/init.d/simpleubiquiti restart >/dev/null 2>&1 || true
exit 0
EOF
chmod 0755 "${BIN_CTRL}/postinst"

cat > "${BIN_CTRL}/prerm" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
/etc/init.d/simpleubiquiti stop >/dev/null 2>&1 || true
if [ "${1:-remove}" != "upgrade" ]; then
	/etc/init.d/simpleubiquiti disable >/dev/null 2>&1 || true
fi
exit 0
EOF
chmod 0755 "${BIN_CTRL}/prerm"

build_ipk "$BIN_DATA" "$BIN_CTRL" "${OUT_DIR}/simpleubiquiti_${PKG_VER}_${TARGET_ARCH}.ipk"

# ---------------------------------------------------------------------------
# 2. LuCI frontend package: luci-app-simpleubiquiti_<ver>_all.ipk
# ---------------------------------------------------------------------------
LUCI_DATA="${WORK_DIR}/luci_data"
LUCI_CTRL="${WORK_DIR}/luci_ctrl"
mkdir -p "${LUCI_DATA}/usr/share/luci/menu.d" "${LUCI_DATA}/usr/share/rpcd/acl.d" "${LUCI_DATA}/www" "${LUCI_CTRL}"

cp "${ROOT_DIR}/openwrt/files/usr/share/luci/menu.d/luci-app-simpleubiquiti.json" "${LUCI_DATA}/usr/share/luci/menu.d/"
cp "${ROOT_DIR}/openwrt/files/usr/share/rpcd/acl.d/luci-app-simpleubiquiti.json" "${LUCI_DATA}/usr/share/rpcd/acl.d/"
cp -R "${ROOT_DIR}/openwrt/files/www/"* "${LUCI_DATA}/www/"

LUCI_SIZE="$(du -sk "$LUCI_DATA" | awk '{print $1}')"
cat > "${LUCI_CTRL}/control" <<EOF
Package: luci-app-simpleubiquiti
Version: ${PKG_VER}
Depends: simpleubiquiti, luci-base, rpcd
Section: luci
Architecture: all
Installed-Size: ${LUCI_SIZE}
Description: LuCI interface for SimpleUbiquiti controller
EOF

cat > "${LUCI_CTRL}/postinst" <<'EOF'
#!/bin/sh
[ -n "${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache* /tmp/luci-modulecache/* 2>/dev/null || true
/etc/init.d/rpcd restart >/dev/null 2>&1 || true
exit 0
EOF
chmod 0755 "${LUCI_CTRL}/postinst"

build_ipk "$LUCI_DATA" "$LUCI_CTRL" "${OUT_DIR}/luci-app-simpleubiquiti_${PKG_VER}_all.ipk"
