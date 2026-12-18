# Standalone invocation of OpenWrt's official package-pack.mk on non-Linux
# build hosts. A Go static executable does not need a target sysroot.
# Only generated paths inside a temporary directory may be used here.
SHELL:=/bin/bash
TOPDIR:=$(SDK)
INCLUDE_DIR:=$(SDK)/include
SCRIPT_DIR:=$(SDK)/scripts
STAGING_DIR_HOST:=$(WORK)/host
STAGING_DIR_ROOT:=$(WORK)/stage
PKG_NAME:=adshield
PKG_BUILD_DIR:=$(WORK)/build
PKG_INFO_DIR:=$(WORK)/info
PKG_INSTALL_STAMP:=$(WORK)/stamp
TARGET_PATH_PKG:=$(PATH)
TMP_DIR:=$(WORK)
STAMP_BUILT:=$(WORK)/built
PACKAGE_DIR:=$(WORK)/pkgs
PKG_SOURCE_DATE_EPOCH:=$(SOURCE_DATE_EPOCH)
SOURCE:=package/adshield
SECTION:=net
LICENSE:=MIT
MAINTAINER:=AdShield contributors
CONFIG_PACKAGE_adshield:=m
XARGS:=xargs
INSTALL_DIR:=mkdir -p
RSTRIP:=true
empty:=
space:=$(empty) $(empty)
comma:=,
paren_left:=(
paren_right:=)
include $(INCLUDE_DIR)/package-pack.mk
FeedPackageDir=$(PACKAGE_DIR)
# The ELF type and Go build flags are checked before calling make.
CheckDependencies:=
Package/adshield/install=cp -Rp "$(WORK)/tree/." "$(1)/"
Package/adshield/description:=AdShield DNS policy service with a local web console
# Read maintainer scripts into simply-expanded make variables to preserve
# references to shell parameters, then export them under plain names.
Package/adshield/postinst:=$(file <$(HOOKS)/postinst)
# SDK default_prerm reads the file list and stops the service exactly once.
shvar=$(subst /,_,$(1))
define shexport
  $(eval export $(call shvar,$(1)):=$$(value $(1)))
endef
$(eval $(call BuildTarget/ipkg,adshield))
.PHONY: package
package: $(PACK_adshield)
