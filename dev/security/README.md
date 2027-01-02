# ローカル動的診断

リポジトリルートで実行します。既存の compose.yaml / compose.test.yaml とは
別プロジェクトです。ローカルの .env は使わず、サンプル設定を読み込みます。

```sh
docker compose -f compose.security.yaml up --build -d
docker compose -f compose.security.yaml ps -a
```

| 入口 | URL |
| --- | --- |
| Frontend | http://localhost:13000 |
| Auth | http://localhost:18000 |
| API | http://localhost:18001 |

ホストに公開するのはnginxのloopbackポートだけです。AuthとAPIでは
`/internal` と `/internal/` 配下を403にします。Frontendにはこの制限を
追加しません。Frontendからの内部通信はサービスDNSで直接行います。

これはHTTPRouteの公開範囲の近似です。Envoyとnginxのパス正規化、TLS、
Cloudflare、CiliumのServiceAccount別制御は再現しません。
Frontendは開発モードなので、CSP等の結果は本番設定と区別してください。

DBはMySQL 8.4、tmpfs上の診断専用DBです。停止・再作成によってデータが
消える前提で使用してください。署名鍵も本番と共有しません。
メールはMailpitへ送信します。アプリの実行時ネットワークはinternalにしており、
Discord/GAS等への外向き通信は許可しません。ブラウザ自体の通信はこの
制限の対象外なので、診断中はDiscord等の外部リンクを操作しないでください。
イメージ取得・ビルド時は依存パッケージのダウンロードが必要です。
nginxだけはポート公開用のedgeネットワークにも接続しています。

## MicroK8s での Cilium 回帰試験

Compose とは別に、試験用クラスターで Cilium の L7 制御と標準の Envoy
設定を有効にし、更新した API・Auth と Chart を適用してから実行します。
接続先がローカルの試験環境であることを確認してください。

```sh
microk8s kubectl -n unique-test exec -i deploy/front-server -c unique-front -- bun run - < dev/security/cilium-regression.ts
```

Front の ServiceAccount から副作用のない未認証リクエストを送り、
バックアップコードのメソッド制限と ULID の検証を確認します。
アプリが付与する `X-Request-ID` の有無で、Envoy とアプリの拒否を区別します。

## 公開範囲の確認

```sh
sh dev/security/check-boundary.sh
```

Auth discoveryが応答し、内部パスが403になることを確認します。
起動直後に失敗する場合はログでマイグレーション・アプリの起動を確認してください。

```sh
docker compose -f compose.security.yaml logs --tail=80
```

## ZAP

ホスト上のZAPでブラウザを起動し、上記のlocalhostの3ポートだけを
Contextの対象に設定します。localhost:8000等の通常開発環境は対象外です。
対象URLの正規表現は `http://localhost:(13000|18000|18001)(/.*)?` です。
パスの除外で内部APIを隠すのではなく、nginxによる拒否を通して診断します。

まずテストユーザー `test` / `testpassword` でログインし、通常操作の
通信を受動解析します。その後、この診断専用環境に限定してActive Scanを
実行します。実在するユーザーのデータ・資格情報を持ち込まないでください。
ログイン後の診断では、ZAPがセッションを維持し、ログイン画面だけを
繰り返し取得していないことも確認してください。

このComposeにはOIDCテストクライアントを含めていません。
既存のtest:oidcは別構成用なので、そのまま実行しないでください。

## 終了

```sh
docker compose -f compose.security.yaml down
```

本番や通常開発のComposeプロジェクトを停止する必要はありません。
