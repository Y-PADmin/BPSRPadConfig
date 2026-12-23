# BPSRパッドコンフィグ修正ツール　v1.0
運営さんへ
このツールを否定するならゲーム内で設定出来るようにしてください(切実)

## 起動
Windows 10 / 11 の 64 ビット版向けです。ZIP を展開し、BPSRPadConfig.exe をダブルクリックします。
EXE 単体で起動できます。インストール、追加ランタイム、ブラウザー、Stellar、管理者権限は不要です。
Windows 標準のウィンドウと XInput を使います。署名のない非公式ツールです。
設定の編集はゲームを終了してから行ってください。ゲームの更新により新しい形式が採用されると、読み取りや反映ができなくなることがあります。

## 保存先
通常のランチャー版
%USERPROFILE%\AppData\LocalLow\bokura\StarASIA\localsave\Env1\{アカウントフォルダー}\localsave.bytes

Steam 版
%USERPROFILE%\AppData\LocalLow\bokura\StarASIA_STEAM\localsave\Env1\{アカウントフォルダー}\localsave.bytes

キャラクター UID のフォルダーの一つ上にあるファイルが対象です。旧設定と新設定が同居している場合は BKRAccountInputConfigData を優先します。
同じアカウント内のキャラクターに共通で適用される可能性があります。

## 選択と再スキャン
起動時と「再スキャン」時に bokura 内の各版の localsave\Env1 直下にあるアカウントフォルダーを調べます。
現行の入力設定を読み取れたファイルを、更新の新しい順に表示します。UID 表示は数字のサブフォルダー名から取得します。
初回の候補が1件なら自動で開きます。複数あるときは検出一覧で版と UID を確認して選択してください。
「手動選択」では目的のフォルダー内の localsave.bytes を選択します。
フォルダーとボタン表記は %LOCALAPPDATA%\BPSRPadConfig\settings.json に記録します。
次回は同じファイルを優先します。元のファイルが見つからないときは別のアカウントを勝手に選択しません。
前回の選択を初期化するには、ツールを閉じて settings.json を別の場所に移動してください。

## 編集
Xbox・PlayStation・Nintendo は物理位置に対応する表示名です。表記を変えても保存データは変化しません。
入力の検出は XInput 対応のパッドを使用します。通常のボタン選択はパッド未接続でも可能です。
「個別」の一覧はゲーム画面と同じ順番で、基本・撮影・クイックホイール・釣りを表示します。
基本では共通操作も先頭に表示します。他の3モードでは個別の操作を先に確認できるよう共通操作を隠します。
「共通を表示」を選ぶと基本の共通操作を上に表示できます。表示切り替えで設定値は変わりません。
通常は「基本」の操作を変更した時点で、UI・タワー防衛に存在する同一項目へ主ボタンと補助ボタンを反映します。「検出」と未設定への変更も対象です。
例として、基本のジャンプを変更すると、UI・タワー防衛も含めて3件の変更になります。「変更のみ」で各行を確認できます。自動反映された行は通常は読み取り専用です。
UI固有の操作、撮影、釣り、クイックホイール、演奏の各設定は連動しません。
「拡張設定」は起動時にオフです。※通常は使用しません。
チェックを入れると、UI・演奏・タワー防衛・全モードなどを選べます。オンの間は各モードを独立して編集できます。切り替えだけでは値は変わりません。オフに戻して基本で同じ操作を変更すると、再びその項目が連動します。
「変更のみ」では表示中の分類にかかわらず全モードの変更を確認できます。
一覧で補助ボタンと主ボタンを選びます。ホイールまたは右のスクロールバーで移動します。
「検出」を押し、パッドのボタンを1つ押すと主ボタンに設定します。複数接続時は PAD 番号を指定できます。
右上の16個の表示が入力に合わせて点灯します。同時押しも確認できます。直近の入力はボタンを離しても表示されます。
滑空を設定する場合は、滑空をセットした環境共鳴能力の行で補助と主ボタンを指定します。
操作名はゲーム画面に合わせています。画面で確認できなかった項目は内部名からの仮訳です。
「変更のみ」は全モードにわたって未保存の変更を一覧表示します。「元に戻す」は未保存の変更をまとめて取り消します。

## 別キャラの設定を参照
1. 上の「検出一覧・編集先」で、ボタン配置を変更したいアカウントを選びます。
2. 下の「参照元」で、使いたいボタン配置のアカウントを選びます。
3. 「別キャラの設定を参照」を押し、参照元と編集先を確認して取り込みます。
4. 「変更のみ」で内容を確認し、「バックアップして保存」で確定します。「元に戻す」は未保存の編集をすべて取り消します。

参照元は読み取り専用です。プルダウンを選んだだけでは変更されません。
取り込みは拡張設定のオン・オフにかかわらず全モードが対象です。共通の操作の主ボタンと補助ボタンのみを取り込みます。
参照元のモードごとの割り当てを保持します。対応する未保存の変更は置き換わります。キーボードや他のゲーム設定は変更しません。
UID が複数あっても同じアカウント設定を共有する場合は1件にまとめます。編集中のファイルは参照元に表示されません。

## 保存と復元
「バックアップして保存」で、同じフォルダーに localsave.bytes.日時.bak を作成し、検証後に元ファイルを更新します。
外部でファイルが変わっていた場合は上書きを中止します。再スキャンして読み直してください。
復元時はゲームとツールを終了し、現在のファイルを退避してから、戻したい .bak のコピーを localsave.bytes という名前にします。
ゲーム側で組み合わせの制限や再設定が行われる場合があります。実際の操作も確認してください。

## ビルド

Go 1.23 以降で `source` 内から実行してください。

```powershell
go build -buildvcs=false -ldflags="-H windowsgui -s -w" -o BPSRPadConfig.exe .
```

`go test ./...` でテストできます。実ゲームの設定ファイルを必要とするテストは、ファイルがない場合スキップされます。

## 参考・ライセンス

参考 https://github.com/kokoukohiro/BPSRControllerHelper
Brotli v1.1.1 https://github.com/andybalholm/brotli

Copyright (c) 2009, 2010, 2013-2016 by the Brotli Authors.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
