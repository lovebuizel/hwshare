# hwshare

簡潔的桌面硬體規格分享工具。開啟後一眼看完主要規格，可複製文字或圖片分享。

![Go](https://img.shields.io/badge/Go-1.25+-00ADD8?logo=go&logoColor=white)
![Wails](https://img.shields.io/badge/Wails-v2-red)
![Platform](https://img.shields.io/badge/platform-Windows%20%7C%20macOS-lightgrey)

![hwshare demo](demo.png)

## 功能

- 顯示 CPU、主機板、GPU、RAM、SSD／HDD、OS
- RAM：總容量 + 各條製造商／料號／DDR 世代／頻率
- 儲存裝置：SSD 與 HDD 分開，逐顆顯示原始型號
- 有獨顯時不顯示 CPU 內顯
- 多張獨顯／多顆 SSD 分行列出
- **複製文字** / **複製圖片**

系統回傳什麼就顯示什麼，不做品牌短名對照或料號產品名推論。

## 下載

到 [Releases](../../releases) 下載最新 `hwshare.exe`（Windows）。

## 開發

需求：Go、Node.js、[Wails CLI](https://wails.io/docs/gettingstarted/installation)

```bash
git clone https://github.com/lovebuizel/hwshare.git
cd hwshare
go mod tidy
cd frontend && npm install && cd ..

# 開發
wails dev

# 建置
wails build
# 產出：build/bin/hwshare.exe
```

## 複製文字範例

```
hwshare
────────
CPU      AMD Ryzen 7 7700 · 8C/16T
Board    Gigabyte Technology Co., Ltd. B650I AORUS ULTRA
GPU      NVIDIA GeForce RTX 4080 SUPER
RAM      64 GB
         2 × Kingston KF560C30-32 DDR5 32 GB 4800 MHz
SSD      CT2000T500SSD8 2 TB
         KIOXIA-EXCERIA G2 SSD 1 TB
HDD      —
OS       Windows 11 Pro
```

## 專案結構

```
hwshare/
├── app.go / main.go     # Wails 應用與剪貼簿 API
├── hw/                  # 硬體資訊收集（Windows / macOS）
├── frontend/            # 介面（Vite + vanilla JS）
└── build/bin/           # 建置產物（不進 git）
```

## License

MIT
