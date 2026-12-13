# MetaScope · 观元 Makefile
# 支持一键生成 macOS .icns 图标、构建 .app Bundle 并打包 .dmg 安装镜像

APP_NAME      ?= MetaScope
BINARY_NAME   ?= metascope
BUNDLE_ID     ?= com.metascope.app
VERSION       ?= 1.0.0
MIN_MACOS     ?= 12.0
# 支持 arm64 / amd64 / universal，默认自动检测当前 Mac 架构
ARCH          ?= $(shell uname -m | sed 's/x86_64/amd64/')
# 默认使用 ad-hoc 签名 (-)，发布分发时可覆盖为 Developer ID 证书名称
SIGN_IDENTITY ?= -

CMD_PKG       := ./cmd/metascope
DIST_DIR      := dist
BIN_DIR       := bin
APP_BUNDLE    := $(DIST_DIR)/$(APP_NAME).app
DMG_STAGING   := $(DIST_DIR)/.dmg-staging
DMG_NAME      := $(APP_NAME)-$(VERSION)-darwin-$(ARCH).dmg
DMG_PATH      := $(DIST_DIR)/$(DMG_NAME)

ICON_PNG      := assets/icons/app.png
ICON_ICNS     := assets/icons/app.icns

GO            ?= go
LDFLAGS       := -s -w

define ICON_GEN_PY
import os, sys
from PIL import Image, ImageFilter

src, iconset_dir = sys.argv[1], sys.argv[2]
img = Image.open(src).convert("RGBA")

canvas_size = 1024
icon_size = 824
offset = (canvas_size - icon_size) // 2
resized = img.resize((icon_size, icon_size), Image.Resampling.LANCZOS)

shadow_alpha = resized.getchannel("A")
shadow = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
shadow_layer = Image.new("RGBA", (icon_size, icon_size), (0, 0, 0, 90))
shadow.paste(shadow_layer, (offset, offset + 14), shadow_alpha)
shadow = shadow.filter(ImageFilter.GaussianBlur(radius=18))

master = Image.new("RGBA", (canvas_size, canvas_size), (0, 0, 0, 0))
master = Image.alpha_composite(master, shadow)
master.paste(resized, (offset, offset), resized)

sizes = [
    ("icon_16x16.png", 16), ("icon_16x16@2x.png", 32),
    ("icon_32x32.png", 32), ("icon_32x32@2x.png", 64),
    ("icon_128x128.png", 128), ("icon_128x128@2x.png", 256),
    ("icon_256x256.png", 256), ("icon_256x256@2x.png", 512),
    ("icon_512x512.png", 512), ("icon_512x512@2x.png", 1024),
]
for name, sz in sizes:
    master.resize((sz, sz), Image.Resampling.LANCZOS).save(os.path.join(iconset_dir, name), format="PNG")
endef
export ICON_GEN_PY

define INFO_PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleName</key>
	<string>$(APP_NAME)</string>
	<key>CFBundleDisplayName</key>
	<string>$(APP_NAME)</string>
	<key>CFBundleIdentifier</key>
	<string>$(BUNDLE_ID)</string>
	<key>CFBundleVersion</key>
	<string>$(VERSION)</string>
	<key>CFBundleShortVersionString</key>
	<string>$(VERSION)</string>
	<key>CFBundleExecutable</key>
	<string>$(BINARY_NAME)</string>
	<key>CFBundleIconFile</key>
	<string>app.icns</string>
	<key>CFBundlePackageType</key>
	<string>APPL</string>
	<key>CFBundleInfoDictionaryVersion</key>
	<string>6.0</string>
	<key>LSMinimumSystemVersion</key>
	<string>$(MIN_MACOS)</string>
	<key>NSHighResolutionCapable</key>
	<true/>
	<key>NSSupportsAutomaticGraphicsSwitching</key>
	<true/>
	<key>CFBundleDocumentTypes</key>
	<array>
		<dict>
			<key>CFBundleTypeName</key>
			<string>Image Files</string>
			<key>CFBundleTypeRole</key>
			<string>Viewer</string>
			<key>LSItemContentTypes</key>
			<array>
				<string>public.image</string>
			</array>
		</dict>
		<dict>
			<key>CFBundleTypeName</key>
			<string>Video Files</string>
			<key>CFBundleTypeRole</key>
			<string>Viewer</string>
			<key>LSItemContentTypes</key>
			<array>
				<string>public.movie</string>
			</array>
		</dict>
	</array>
</dict>
</plist>
endef
export INFO_PLIST

.PHONY: help run test clean icon-mac build-mac build-win app dmg dmg-universal

help:
	@echo "MetaScope Makefile 常用命令:"
	@echo "  make dmg                   一键构建 macOS .app 并打包 .dmg (当前架构: $(ARCH))"
	@echo "  make dmg ARCH=arm64        打包 Apple Silicon (M 系列) .dmg"
	@echo "  make dmg ARCH=amd64        打包 Intel Mac .dmg"
	@echo "  make dmg-universal         打包 Universal (arm64 + amd64 通用) .dmg"
	@echo "  make app                   仅构建 macOS $(APP_BUNDLE)"
	@echo "  make icon-mac              从 $(ICON_PNG) 重新生成 $(ICON_ICNS)"
	@echo "  make build-win             交叉编译 Windows GUI 单文件 ($(BIN_DIR)/$(BINARY_NAME).exe)"
	@echo "  make run                   开发模式运行"
	@echo "  make test                  运行全部单元测试"
	@echo "  make clean                 清理 $(DIST_DIR)/ 和 $(BIN_DIR)/"

run:
	$(GO) run $(CMD_PKG)

test:
	$(GO) test -v ./...

clean:
	rm -rf "$(DIST_DIR)" "$(BIN_DIR)"

# -----------------------------------------------------------------------------
# 1. 生成 macOS .icns 图标
# -----------------------------------------------------------------------------
icon-mac:
	@rm -f "$(ICON_ICNS)"
	@$(MAKE) "$(ICON_ICNS)"

$(ICON_ICNS): $(ICON_PNG)
	@echo "==> 正在生成 macOS 图标: $(ICON_ICNS)"
	@set -e; \
	TMP_DIR=$$(mktemp -d); \
	ICONSET="$$TMP_DIR/app.iconset"; \
	mkdir -p "$$ICONSET"; \
	if python3 -c "import PIL" >/dev/null 2>&1; then \
		python3 -c "$$ICON_GEN_PY" "$(ICON_PNG)" "$$ICONSET"; \
	else \
		sips -z 16 16     "$(ICON_PNG)" --out "$$ICONSET/icon_16x16.png"      >/dev/null; \
		sips -z 32 32     "$(ICON_PNG)" --out "$$ICONSET/icon_16x16@2x.png"   >/dev/null; \
		sips -z 32 32     "$(ICON_PNG)" --out "$$ICONSET/icon_32x32.png"      >/dev/null; \
		sips -z 64 64     "$(ICON_PNG)" --out "$$ICONSET/icon_32x32@2x.png"   >/dev/null; \
		sips -z 128 128   "$(ICON_PNG)" --out "$$ICONSET/icon_128x128.png"    >/dev/null; \
		sips -z 256 256   "$(ICON_PNG)" --out "$$ICONSET/icon_128x128@2x.png" >/dev/null; \
		sips -z 256 256   "$(ICON_PNG)" --out "$$ICONSET/icon_256x256.png"    >/dev/null; \
		sips -z 512 512   "$(ICON_PNG)" --out "$$ICONSET/icon_256x256@2x.png" >/dev/null; \
		sips -z 512 512   "$(ICON_PNG)" --out "$$ICONSET/icon_512x512.png"    >/dev/null; \
		sips -z 1024 1024 "$(ICON_PNG)" --out "$$ICONSET/icon_512x512@2x.png" >/dev/null; \
	fi; \
	iconutil -c icns "$$ICONSET" -o "$(ICON_ICNS)"; \
	rm -rf "$$TMP_DIR"
	@echo "==> 已生成 $(ICON_ICNS)"

# -----------------------------------------------------------------------------
# 2. 编译 macOS / Windows 二进制
# -----------------------------------------------------------------------------
build-mac:
	@mkdir -p "$(DIST_DIR)"
ifeq ($(ARCH),universal)
	@echo "==> 正在编译 macOS Universal 二进制 (arm64 + amd64)..."
	CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 $(GO) build -ldflags="$(LDFLAGS)" -o "$(DIST_DIR)/$(BINARY_NAME)-arm64" $(CMD_PKG)
	CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS)" -o "$(DIST_DIR)/$(BINARY_NAME)-amd64" $(CMD_PKG)
	lipo -create -output "$(DIST_DIR)/$(BINARY_NAME)" "$(DIST_DIR)/$(BINARY_NAME)-arm64" "$(DIST_DIR)/$(BINARY_NAME)-amd64"
	rm -f "$(DIST_DIR)/$(BINARY_NAME)-arm64" "$(DIST_DIR)/$(BINARY_NAME)-amd64"
else
	@echo "==> 正在编译 macOS 二进制 (darwin/$(ARCH))..."
	CGO_ENABLED=0 GOOS=darwin GOARCH=$(ARCH) $(GO) build -ldflags="$(LDFLAGS)" -o "$(DIST_DIR)/$(BINARY_NAME)" $(CMD_PKG)
endif

build-win:
	@mkdir -p "$(BIN_DIR)"
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 $(GO) build -ldflags="$(LDFLAGS) -H=windowsgui" -o "$(BIN_DIR)/$(BINARY_NAME).exe" $(CMD_PKG)

# -----------------------------------------------------------------------------
# 3. 组装 macOS .app Bundle
# -----------------------------------------------------------------------------
app: $(ICON_ICNS) build-mac
	@echo "==> 正在组装 $(APP_BUNDLE)..."
	@rm -rf "$(APP_BUNDLE)"
	@mkdir -p "$(APP_BUNDLE)/Contents/MacOS" "$(APP_BUNDLE)/Contents/Resources"
	@mv "$(DIST_DIR)/$(BINARY_NAME)" "$(APP_BUNDLE)/Contents/MacOS/$(BINARY_NAME)"
	@chmod +x "$(APP_BUNDLE)/Contents/MacOS/$(BINARY_NAME)"
	@cp "$(ICON_ICNS)" "$(APP_BUNDLE)/Contents/Resources/app.icns"
	@printf '%s\n' "$$INFO_PLIST" > "$(APP_BUNDLE)/Contents/Info.plist"
	@echo "==> 正在签名 $(APP_BUNDLE) (identity: $(SIGN_IDENTITY))..."
	@codesign --force --deep --sign "$(SIGN_IDENTITY)" "$(APP_BUNDLE)"
	@echo "==> .app 构建完成: $(APP_BUNDLE)"

# -----------------------------------------------------------------------------
# 4. 一键打包 .dmg 磁盘镜像
# -----------------------------------------------------------------------------
dmg: app
	@echo "==> 正在制作 DMG 镜像: $(DMG_PATH)"
	@rm -rf "$(DMG_STAGING)" "$(DMG_PATH)"
	@mkdir -p "$(DMG_STAGING)"
	@cp -R "$(APP_BUNDLE)" "$(DMG_STAGING)/"
	@ln -s /Applications "$(DMG_STAGING)/Applications"
	@hdiutil create \
		-volname "$(APP_NAME)" \
		-srcfolder "$(DMG_STAGING)" \
		-ov \
		-format UDZO \
		-imagekey zlib-level=9 \
		"$(DMG_PATH)"
	@rm -rf "$(DMG_STAGING)"
	@echo "==> DMG 制作完成: $(DMG_PATH) ($$(du -sh "$(DMG_PATH)" | awk '{print $$1}'))"

dmg-universal:
	@$(MAKE) dmg ARCH=universal
