# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## 概要

Windows 11 x64 向けデスクトップペット（Go、外部依存なし、cgo なし）。Win32 API を `syscall.LazyDLL` で直接呼ぶ単一 EXE。任意で `hooks.py` が Claude Code / Codex CLI / Antigravity のフックから `ClawdDesk.exe --event ...` を呼び、作業状態をペットに反映する。ユーザー向け仕様は `README.md`（日本語）にあり、挙動を変えたら README の該当節も更新する（README は配布 ZIP に同梱される）。

## コマンド

リポジトリのルートで実行。`-buildvcs=false` が必須。

```sh
go test -buildvcs=false ./...                       # 全 Go テスト
go test -buildvcs=false ./src -run TestSheets -v     # 単一テスト
python test_hooks.py                                 # hooks.py のテスト（unittest ではなく素のスクリプト）
GOOS=windows GOARCH=amd64 go vet -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w -X main.version=<版>" -o ClawdDesk.exe ./src  # 版はメニューに表示
build.bat [package]       # Windows 用一括実行（Go テスト→vet→ビルド。package 指定で hooks テストと ZIP 作成も）
bash scripts/test.sh      # テスト→vet→ビルドを一括実行し release/ClawdDesk.exe を出力
python scripts/package.py # release/ に配布 ZIP を作成（test.sh の後）。版数は package.py の VERSION。README の相対リンク先（media/ の画像など）も自動同梱し、欠けていれば中断
```

- スプライト再生成: `python tools/sprites.py`（Pillow 必須）。`src/assets/0〜6.png` を上書きする。プレビュー系 (`preview.py`, `carry_preview.py`) の出力はリポジトリの 1 階層上。スプライトを変えたら `python tools/readme_gif.py` で README 用の `media/demo.gif` も再生成する（`COUNTS`/`PERIODS` は Go 側の値の写し）。

## アーキテクチャ

`src/` は単一の `package main`。

- **プラットフォーム非依存のロジック**（`motion.go` `reactions.go` `gaze.go` `input.go` `observe.go` `direct.go` `wardrobe.go`）は Win32 を呼ばない純粋な状態機械で、時刻 `t`（起動からの ms）を引数で受け取る。テスト（`*_test.go`）はこれらだけを対象にする。新しい判定ロジックはここに置き、Win32 呼び出しから分離すること。
- **`*_windows.go`** が OS 境界:
  - `main_windows.go` — DLL 呼び出しヘルパー (`ui`/`call`)、グローバル状態、レイヤードウィンドウ描画 (`render`)、トレイ、メニュー、ウィンドウプロシージャ `proc`、`main`。
  - `raw_windows.go` — Raw Input の登録/解除 (`listen`/`listenKeys`) と受信処理 (`observe`)、本体の直接ドラッグ。
  - `sensors_windows.go` — 定期タイマーでの CPU 負荷・無操作時間・Explorer 進捗ウィンドウ検出 (`monitor`)、`--event` 引数処理 (`notify`)、フレーム決定 (`frame`)。
- **単一インスタンスと IPC**: ウィンドウクラス名 `ClawdDesk.71D84` で既存インスタンスを `FindWindowW` で探す。2 回目の起動は `0x8002`（ホームへ戻す）を送って終了、`--event <start|done|error|end> <16進ID>` は `0x8003` を `PostMessageW` して終了。`0x8001` はトレイコールバック。`hooks.py` のセッション ID は sha256 先頭 8 桁の 16 進で、`notify` の `ParseUint(...,16,32)` と対応している。
- **反応の優先順位**: `signals.pick`（`reactions.go`）が「完了/失敗演出 → Enter 打鍵（`signals.hit`） → Enter 2 回押しの追加アクション（`encore`） → 復帰 → タイピング → エージェント作業 → ファイルコピー → 高負荷 → 居眠り/熟睡 → 夜間 → 通常」の順で行番号を返す。手動操作（ドラッグ・クリック・ジェスチャー）は `motion` 側で優先される。
- **スプライトシートの行 = アニメーション ID**: 各シートは 192×208 px のフレームを横 8 枚 × 22 行（1536×4576）。行 0〜8 のフレーム数/周期は `motion.go` の `counts`/`periods`、行 9〜21 は `reactions.go` の定数（`typing`〜`enter`）と `init()` で追加される。行を追加・変更する場合は `tools/sprites.py`（行ごとのフレーム数リストと Mix の行→衣装対応表）、`counts`/`periods`、`TestSheets` を同時に揃える必要がある。
- **衣装**: `0.png`=なし、`1〜5.png`=工事作業員/魔法使い/探検家/筋トレ/サイバーパンク、`6.png`=Mix（`sprites.py` 末尾で他シートの行を合成）。`names` の順と一致。`WardrobeVersion` 2 で筋トレを 4 に挿入し v1 の Mix(4) を 5 へ、3 でサイバーパンクを 5 に挿入し v2 の Mix(5) を 6 へ移行する（`skinIndex`、現行値は `wardrobeVersion`）。`TestSheets` が衣装色の有無と空フレームを検証する。サイバーパンク（`sprites.py` の `phones`）は純黒を使わない（`TestEyeFrames` が黒画素を目として数える）。
- **Enter 2回押しの追加アクションとサイズ**: `extra.go` の `encore`（1 秒以内の 2 回押しを 1 回と数え、1/N で `extraRows` から 1 つを予約し、`signals.pick` で打鍵終了後に返す）と `zoom`（Ctrl＋ホイール、16px 刻み、`minWidth`〜`maxWidth`）。幅は `config.Width`（px）が正で、`Scale` は旧版のために最寄りのプリセット番号を残す。`version` は `-X main.version` で埋め込み、`build.bat`/`test.sh` は `CLAWD_VERSION` か `git describe` を使う。
- **設定**: `%APPDATA%\ClawdDesk\settings.json` に `config` 構造体をそのまま JSON 保存。`decodeConfig`/`skinIndex` が旧版（`WardrobeVersion==0`）の衣装番号を移行する。フィールド名を変えると既存ユーザーの設定が失われるため互換性に注意。

## 守ること（README の仕様に由来する不変条件）

- プライバシー: タイピング判定は Raw Input のヘッダー種別のみ使う。例外は Enter と矢印キーの判定で、`keyPacket`（`raw_windows.go`）が RAWKEYBOARD の Flags/VKey だけを読み、`enterKey.press`（VK_RETURN）と `arrow`（VK_LEFT〜VK_DOWN、`gaze.go`）で判定して即破棄する（`TestEnterOnly`・`TestArrowGaze`）。有効な Enter・矢印キーはタイピング判定に数えない（`ownKey`、`TestOwnKeys`）。キーコード・文字列を保存・送信・他用途に使わない。「Enterキー」「矢印キー」が両方オフならペイロードを要求しない（`TestMouseNeverTypes`、`observe.go` はペット位置を参照しない `TestReadOnly`）。`hooks.py` はイベント種別と短縮 ID 以外を EXE に渡さない（`test_hooks.py` が `session_id` 非漏洩を検証）。外部通信・管理者権限・自動起動登録を追加しない。
- 非表示中・休止中・検知オフ時は Raw Input 登録を解除し、描画タイマーを止める。Win+D は Raw Input とは別の低レベルキーボードフックで D と修飾キーの状態を判定し、入力は Windows に渡す。キーコードは保存・送信しない。一時格納前の表示状態はメモリだけに保持し、手動表示操作で復帰待ちを解除する。
- `hooks.py` は標準 JSON のみ扱い、コメント・重複キー・シンボリックリンクの設定ファイルは変更せず中断、更新前にバックアップを作る。install を 2 回実行しても重複登録しない（冪等）こと、remove で元の内容に戻ることがテストされている。

### ユーザーの確認依頼方法

- 現在動いているアプリを止める
- 本番向けビルドを実行し、アプリを立ち上げた上で確認を依頼する

### ユーザーからの特殊指示

「～としてリリース」と指示があったら、次の作業を一括して行う（～は版。例：「0.8.8としてリリース」）。

- 変更のコミット
- PUSH、mainマージ
- ローカルのmainでpullし、リモートと同期
- ビルド済みexeのリリース（GitHub のリリース `v<版>`）


- Antigravity は `hooks.py install agy` または `install all` でグローバル設定の `clawddesk` キーを管理する。ワークスペース設定は変更しない。イベントは camelCase 入力で、通知の標準出力は `{}`。
