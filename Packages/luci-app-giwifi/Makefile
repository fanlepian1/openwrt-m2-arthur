include $(TOPDIR)/rules.mk

PKG_NAME:=luci-app-giwifi
PKG_VERSION:=1.0.0
PKG_RELEASE:=1
PKG_LICENSE:=MIT
PKGARCH:=all

include $(INCLUDE_DIR)/package.mk

define Package/luci-app-giwifi
  SECTION:=luci
  CATEGORY:=LuCI
  SUBMENU:=3. Applications
  TITLE:=GIWIFI captive portal login
  DEPENDS:=+luci-base +python3-light +python3-urllib +python3-codecs +python3-openssl +openssl-util
endef

define Package/luci-app-giwifi/conffiles
/etc/config/giwifi
endef

define Build/Compile
endef

define Package/luci-app-giwifi/install
	$(INSTALL_DIR) $(1)/etc/config $(1)/etc/init.d $(1)/usr/libexec
	$(INSTALL_CONF) ./files/giwifi.conf $(1)/etc/config/giwifi
	$(INSTALL_BIN) ./files/giwifi.init $(1)/etc/init.d/giwifi
	$(INSTALL_BIN) ./files/giwifi.py $(1)/usr/libexec/giwifi
	$(INSTALL_DIR) $(1)/usr/share/luci/menu.d $(1)/usr/share/rpcd/acl.d $(1)/www/luci-static/resources/view/giwifi
	$(INSTALL_DATA) ./files/luci-menu.json $(1)/usr/share/luci/menu.d/luci-app-giwifi.json
	$(INSTALL_DATA) ./files/rpcd-acl.json $(1)/usr/share/rpcd/acl.d/luci-app-giwifi.json
	$(INSTALL_DATA) ./files/settings.js $(1)/www/luci-static/resources/view/giwifi/settings.js
endef

$(eval $(call BuildPackage,luci-app-giwifi))
