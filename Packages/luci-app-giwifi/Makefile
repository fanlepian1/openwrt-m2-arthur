include $(TOPDIR)/rules.mk

PKG_NAME:=luci-app-giwifi
PKG_VERSION:=1.0.0
PKG_RELEASE:=2
PKG_LICENSE:=MIT
PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1

GO_PKG:=github.com/fanlepian1/openwrt-m2-arthur/giwifi
GO_PKG_LDFLAGS:=-s -w

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/luci-app-giwifi
  SECTION:=luci
  CATEGORY:=LuCI
  SUBMENU:=3. Applications
  TITLE:=GIWIFI captive portal login
  DEPENDS:=$(GO_ARCH_DEPENDS) +luci-base +ca-bundle
endef

define Package/luci-app-giwifi/conffiles
/etc/config/giwifi
endef

define Build/Prepare
	$(INSTALL_DIR) $(PKG_BUILD_DIR)
	$(CP) ./files/go.mod ./files/go.sum ./files/giwifi.go $(PKG_BUILD_DIR)/
endef

define Package/luci-app-giwifi/install
	$(INSTALL_DIR) $(1)/etc/config $(1)/etc/init.d $(1)/usr/libexec
	$(INSTALL_CONF) ./files/giwifi.conf $(1)/etc/config/giwifi
	$(INSTALL_BIN) ./files/giwifi.init $(1)/etc/init.d/giwifi
	$(INSTALL_BIN) $(GO_PKG_BUILD_BIN_DIR)/giwifi $(1)/usr/libexec/giwifi
	$(INSTALL_DIR) $(1)/usr/share/luci/menu.d $(1)/usr/share/rpcd/acl.d $(1)/www/luci-static/resources/view/giwifi
	$(INSTALL_DATA) ./files/luci-menu.json $(1)/usr/share/luci/menu.d/luci-app-giwifi.json
	$(INSTALL_DATA) ./files/rpcd-acl.json $(1)/usr/share/rpcd/acl.d/luci-app-giwifi.json
	$(INSTALL_DATA) ./files/settings.js $(1)/www/luci-static/resources/view/giwifi/settings.js
endef

$(eval $(call GoBinPackage,luci-app-giwifi))
$(eval $(call BuildPackage,luci-app-giwifi))
