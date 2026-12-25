# CHANGELOG

twsnmpfc のリリース変更履歴です。

## [v1.73.0] - 2026-12-25

### 🔒 セキュリティ・運用上の注意

- **OpenTelemetry コレクタ（OTLP 受信）のアクセス制限について**:
  - `go.opentelemetry.io/collector/config/confighttp` / `configgrpc` および `github.com/klauspost/compress` の `zstd` デコーダにおける脆弱性（`GHSA-vf52-ppm4-c35w`、`GHSA-fpmh-frq8-7rj8`）への運用緩和策として、OpenTelemetry コレクタ機能を有効にする場合は OTLP/gRPC（`4717`）および OTLP/HTTP（`4718`）ポートへのアクセスを信頼できる送信元のみに制限してください。

### 🐛 バグ修正・安定性向上

- **メール通知（#56, #57）**:
  - 試験メール送信時に保存済みパスワードを補完するように修正
  - 非ASCIIホスト名環境での `HELO` / `Message-ID` 生成による送信エラー対策を追加
- **ARP Watch / 名前解決（#55）**:
  - ARP Watch 無効時でもホスト名固定モードの名前解決を実行するように修正
- **定期レポート / LLM要約**:
  - 定期レポートの LLM 要約リクエストにおけるログ出力制限、タイムアウト設定、エラーハンドリングを改善
- **フロントエンド（spa）**:
  - `minimatch` の override 設定を削除し、`brace-expansion` のバージョン不整合を解消

### 🔒 セキュリティ修正・ライブラリ更新

- **Go モジュール（`go.mod`）**:
  - Go バージョンを `1.26.0` に更新
  - `github.com/labstack/echo/v4` を `v4.16.1` に更新
  - `github.com/go-jose/go-jose/v4` を `v4.1.6` に更新
  - `github.com/gosnmp/gosnmp` を `v1.47.0` に更新
  - `go.opentelemetry.io/otel` 関連パッケージを `v1.47.0` に更新
  - `golang.org/x/crypto` (`v0.57.0`)、`golang.org/x/net` (`v0.60.0`)、`golang.org/x/text` (`v0.42.0`) などの依存パッケージを更新
- **フロントエンド（spa / pwa）**:
  - `dompurify` を `^3.5.1` に更新（spa）
  - `axios` (`0.36.0`), `body-parser` (`^1.20.9`), `brace-expansion` (`^2.1.7`), `compression` (`^1.8.2`), `decode-uri-component` (`^0.5.1`), `fast-uri` (`^3.1.9`), `follow-redirects` (`^1.16.2`), `launch-editor` (`^2.14.2`), `pbkdf2` (`^3.1.7`), `postcss-selector-parser` (`^7.1.8`), `semver`, `serialize-javascript` (`^7.1.3`), `shell-quote` (`^1.11.0`), `source-map-js` (`^1.2.2`) などの依存関係・overrides を更新

---

## [v1.72.0] - 2026-10-01

### 🚀 新機能・機能改善

- **マップダッシュボード公開機能**:
  - 秘密URLキーによる認証不要の読み取り専用マップダッシュボード（`/dashboard/:key`）を追加
  - マップ設定画面での公開有効/無効の切り替え、アクセスキー自動生成、ダッシュボードURLコピー機能
  - 公開API（`/public/api/map/:key`）におけるIPアドレス、MACアドレス、各種ログ等の機密情報サニタイズ処理
  - ダッシュボード上での状態別ノード数KPIチップおよびズーム操作コントロール
- **マップ画像ダウンロード**: マップ表示をPNG画像として保存・ダウンロードする機能を追加
- **SPAフォールバック対応**: `/dashboard/:key` などの動的ルートへの直接アクセスやブラウザリロード時に404エラーとなる問題を解消（`index.html` フォールバック処理を追加）

### 🐛 バグ修正・安定性向上

- **macOS 15（Sequoia）対応**: macOS 15以降のローカルネットワークアクセス制限に対応するため、バイナリビルド時に `Info.plist`（`NSLocalNetworkUsageDescription`）を埋め込むよう改善
- **PINGタイムアウト障害の解消とネットワーク負荷平滑化**:
  - PINGの送受信処理をgoroutine分離し、独立受信ループ・先行パケットドレイン・高精度タイマーを採用してmacOS環境等でのPINGタイムアウト障害を解消
  - ARP解決用に応答待ちを行わない軽量送信API（`SendPing`）を追加
  - ARP Watchにおける5秒バースト一括送信を廃止し、200ms間隔の平滑送信に変更
  - 自動発見（Discover）の並行度抑制（最大16並行）、80msペーサーによるレートリミット、ポートスキャン並行度制限（最大2並行）を導入
  - 自動発見で新規登録されるポーリングの次回実行時刻を分散（ジッター付与）し、初回負荷集中を回避
  - TCPポーリングの即時クローズとリトライ待機処理の改善、ポーリングログの並行マップ競合防止

### 🔒 セキュリティ修正・ライブラリ更新

- `github.com/labstack/echo/v4` を v4.15.3 に更新（CVE-2026-55677 対応）
- `google.golang.org/grpc` を v1.83.2 に更新
- `go.opentelemetry.io/otel/sdk` を v1.45.0 に更新
- `github.com/klauspost/compress` を v1.18.7 に更新

---

## [v1.71.3] - 2026-08-20

### 🚀 新機能・機能改善

- **メール通知**: Microsoft OAuth2 メール通知において、送信先メールサーバー（SMTPサーバー/ポート番号）を指定できる「Microsoft (サーバー指定)」モードを追加
- **DNS解決**: DNSタイムアウト値を引き上げ、ホスト名固定処理やレポート処理での不要なタイムアウトを防止

### 🐛 バグ修正

- **ログイン処理**: フロントエンド（spa）における axios のバージョン調整を行い、ログインに失敗する不具合を解消

### 🔒 セキュリティ修正

- `golang.org/x/text` を更新し DoS 脆弱性（GO-2026-5970）に対応
- フロントエンド（spa / pwa）の `nanoid` を更新し DoS 脆弱性（GHSA-2v37-7h3g-55p8）に対応
- フロントエンド（pwa）の `serialize-javascript` などの依存パッケージを更新

---

## [v1.71.2] - 2026-08-05

### 🐛 バグ修正

- **Bluetoothレポート**: デバイスレポートで最終時間 (Last Time) として最初の時間 (First Time) をパースしていた不具合を修正
- **twpcapレポート**: IP-MAC対応レポートにおいて、最終時間のパースが正しく行われない不具合を修正
- **通知設定**: Microsoft OAuth2通知設定におけるパラメータ名（`MSTenant`、`ClientSecret`）のタイポを修正

### 🔒 セキュリティ修正

- `google.golang.org/grpc` を v1.82.1 にアップグレード
- フロントエンド（spa / pwa）のnpm依存関係におけるセキュリティ脆弱性への対応
  - `dompurify` を v3.4.12 にアップグレード（spa）
  - `axios` の override 設定を v1.7.4 に変更（spa）
  - `body-parser`, `fast-uri`, `postcss`, `svgo`, `tar`, `brace-expansion`, `js-yaml` などの overrides 設定を追加・更新

### 🔧 内部改善

- **Docker**: Dockerfileにおいて、finalイメージにタイムゾーンデータベース（`zoneinfo`）をコピーするように改善

---

## [v1.71.1] - 2026-07-13

### 🐛 バグ修正

- **メール送信**: SMTP認証が機能していなかった不具合を修正
- **メール送信**: 指定したポート番号が go-mail のデフォルトポートに上書きされる不具合を修正

---

## [v1.71.0] - 2026-07-01

### 🔒 セキュリティ修正

- **CVE-2025-22869** : Fluent Bit プラグインの `golang.org/x/crypto` を v0.45.0 にアップグレード
- **CVE-2026-40611** : `github.com/go-acme/lego/v4` を v4.34.0 にアップグレード
- **CVE-2026-29181** : `go.opentelemetry.io/otel` を v1.41.0 にアップグレード
- DOMPurify のアップグレード（spa / pwa）
- js-yaml、ws のアップグレード（Dependabot アラート対応）
- Lego v2 / square/go-jose.v2 を削除し Lego v4 に統一
- axios / tmp の依存関係を更新し、axios を 0.27.2 に固定
- アイコンパスのサニタイズ、OAuth2 ステートの保護、ログへの機密フィールド出力抑制

### 🛡️ コード品質・脆弱性対応（CodeQL）

- SSRF 警告の修正（ポーリングパッケージ、`ValidateURL` エクスポート）
- ネットワークリクエスト非制御データ（SSRF）警告の修正
- メールコンテンツインジェクション警告の修正

### 🔧 内部改善

- `statik` の利用を Go 標準の `embed` に変更（サードパーティ依存を削減）
- Fluent Bit プラグイン（gopsutil 入力・twsnmp 入出力）を廃止・削除
- マップオブジェクトのサイズをスケールダウンするマイグレーション機能（`migrateMapSize`）を実装

### 🐛 バグ修正

- `package-lock.json` から不要な `buffer` モジュールを削除

---

## [v1.70.0] - 2026-06-09

MQTTレポート対応

- MQTT トピックおよびクライアントレポート機能を実装
- MQTT トピックのコピーおよびポーリング追加通知を v-snackbar に統一
- MQTT ポーリング追加時の送信元 IP アドレスからの対象ノード自動選択
- MQTT stats の自動クリーンアップ（ログ保持日数に基づく）
- ノードおよびネットワーク単位でカスタム SNMP ポート番号を設定可能に
- ノードロック機能の追加（マップ上での誤移動防止）
- アイコンへのツールチップ追加（アクセシビリティ向上）

---

## [v1.69.0] - 2026-05-17

UI改善の要望対応、バグ修正

---

## [v1.68.1] - 2026-04-09

環境センサーレポートの改善、バグ修正

---

## [v1.68.0] - 2026-03-28

INKBIRD環境センサーに対応、レポートAPIの対応

---

## [v1.67.0] - 2026-03-13

マップのグループ表示対応

---

## [v1.66.0] - 2026-02-23

SVGアイコン、AI（LLM）アシスト対応

---

## [v1.65.0] - 2026-02-08

FDBテーブル、ポートテーブル、IPv6アドレスのレポートを追加

---

## [v1.64.0] - 2026-01-25

メールのポーリング機能に対応

---

## [v1.63.0] - 2026-01-03

ポーリングから MQTT の Publish に対応

---

## [v1.62.0] - 2025-12-02

SNMP Set 対応

---

## [v1.61.1] - 2025-11-27

Microsoft 環境の OAuth2 でリフレッシュトークンが取得できない問題の修正

---

## [v1.61.0] - 2025-11-20

MQTT サーバー対応

---

## [v1.60.0] - 2025-10-13

メール通知の OAuth2 認証対応

---

## [v1.59.0] - 2025-09-27

ログのポーリングを改善、TwLogeye 連携改善、NetFlow の Fumble レポート追加

---

## [v1.58.0] - 2025-08-17

Webhook による通知・レポート対応、MQTT ポーリング機能

---

## [v1.57.0] - 2025-08-03

アイコンのインポート・エクスポート対応

---

## [v1.56.0] - 2025-07-21

MCP サーバーの改善、syslog の正規化分析対応

---

## [v1.55.0] - 2025-06-30

MCP サーバー対応

---

## [v1.54.0] - 2025-05-31

OpenTelemetry コレクタ対応

---

*それ以前のリリース履歴は [GitHub Releases](https://github.com/twsnmp/twsnmpfc/releases) を参照してください。*
