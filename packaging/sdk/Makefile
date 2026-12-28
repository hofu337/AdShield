# OpenWrt SDK feed recipe, invoked on a Linux SDK host. Keep source outside
# the SDK's build_dir and bind it through the documented symlink.
include $(TOPDIR)/rules.mk

PKG_NAME:=adshield
# An empty release keeps SDK package metadata equal to the numeric app version.
PKG_VERSION:=0.2.0
PKG_RELEASE:=
PKG_MAINTAINER:=AdShield contributors
PKG_LICENSE:=MIT
ADSHIELD_SRC?=$(realpath $(TOPDIR)/package/adshield/source)

include $(INCLUDE_DIR)/package.mk

# Go's linker already removed symbol tables. Retain go version -m metadata.
RSTRIP:=true

define Package/adshield
  SECTION:=net
  CATEGORY:=Network
  TITLE:=AdShield DNS filtering service
endef

define Package/adshield/description
  AdShield DNS policy service with a local web console
endef

define Build/Prepare
	$(INSTALL_DIR) $(PKG_BUILD_DIR)
endef

define Build/Configure
endef

define Build/Compile
	test -f "$(ADSHIELD_SRC)/go.mod"
	python3 -B "$(ADSHIELD_SRC)/packaging/sdk/build_sdk.py" --stage "$(ARCH_PACKAGES)" "$(PKG_BUILD_DIR)/tree"
endef

define Package/adshield/install
	$(CP) $(PKG_BUILD_DIR)/tree/. $(1)/
endef

Package/adshield/postinst:=$(file <$(ADSHIELD_SRC)/packaging/openwrt/postinst)
# SDK default_prerm reads the file list and stops the service exactly once.

$(eval $(call BuildPackage,adshield))
