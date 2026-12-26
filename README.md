# UniQUE - Open ID Connect ID Provider

[![GitHub release](https://img.shields.io/github/release/UniPro-tech/UniQUE.svg)](https://GitHub.com/UniPro-tech/UniQUE/releases/)
[![CodeQL](https://github.com/unipro-tech/unique/actions/workflows/github-code-scanning/codeql/badge.svg)]([https://github.com/ossf/scorecard-action/actions/workflows/codeql-analysis.yml](https://github.com/unipro-tech/unique/actions/workflows/github-code-scanning/codeql))
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/UniPro-tech/UniQUE/badge)](https://scorecard.dev/viewer/?uri=github.com/UniPro-tech/UniQUE)
[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)

このプロジェクトは、[デジタル創作サークルUniProject](https://uniproject.jp)のためのOIDC認証基盤です。
Discord連携機能やアナウンス機能などを持ち合わせており、サークルの円滑な運営のために用いられています。

## Components

このプロジェクトはマイクロサービスアーキテクチャの思想を取り入れ、主に5つのコンポーネントに分離しています。

### Resource API Server

Goで作られたリソースAPIサーバーです。
ここで、UniQUEに保存されたすべてのデータを管理できます。

### Auth Server

認証・認可サーバーです。
ここでは、Open ID Connect 1.0 / OAuth 2.0に基づいた処理を行っています。
また、フロントエンドから受け取る認証リクエストを処理しています。

### Frontend

フロントエンドです。
ユーザーは基本的のこのコンポーネントを経由しWebUIを用いてアクセスします。
Next.jsで制作されており、このコンポーネントからデータベースへのアクセスは許可されていません。

### Mail Server

メールを送るためだけのシステムです。
ここであらゆる種類のメールのテンプレートと変換し、APIサーバー等から送信されたリクエストをもとにメールを配信します。

### UniQUE-DB

これは、マイグレーションファイルが含まれたデータベースマイグレーション用のコンポーネントです。
KubernetesのCronJobにより、1日1回、GitからCloneしたマイグレーションファイルをデータベースに反映します。

また、DBはMySQL互換です。

## デプロイ

Discord のメンバー照会には、API と Discord Bot の両方の Secret に同じ `DISCORD_LOOKUP_KEY`（32 バイト以上の乱数を Base64 化した値）を設定してください。Bot トークンやユーザーの署名鍵とは別の鍵です。照会ごとに対象の Discord ID に限定した有効期間 30 秒のサービス JWT を使います。鍵を設定しない場合、照会は拒否されます。

Kubernetesへのデプロイには `deploy/helm/unique` のHelm Chartを使用します。
リリース版ChartはHarborの `oci://registry.uniproject.jp/infra/unique` に公開されます。
詳しい手順は[デプロイガイド](docs/kubernetes.md)を参照してください。

### Sealed Secretについて

暗号化のためには、下記条件を指定してください。

- mode - strict
- namespace - unique
- public key - `deploy/sealed-secrets/cert.pem`

## Contributing & Development

コントリビュートに興味をお持ちいただき、ありがとうございます！

開発用バックエンドはDocker Composeで起動します。本番のHelm/SealedSecretは対象外です。

1. 各サンプル環境ファイルをローカル用ファイルとしてコピーします。

   ```sh
   cp UniQUE-DB/.env.example UniQUE-DB/.env
   cp UniQUE-API/.env.example UniQUE-API/.env
   cp UniQUE-Auth/.env.example UniQUE-Auth/.env
   cp UniQUE-MailServer/.env.example UniQUE-MailServer/.env
   cp UniQUE-Front/.env.example UniQUE-Front/.env
   cp UniQUE-Front/.env.compose.example UniQUE-Front/.env.compose
   ```

2. Discord、SMTP、GAS連携を試す場合は、対応するローカル環境ファイルにテスト用の値を設定します。
3. バックエンドを起動します。

   ```sh
   docker compose up -d --build
   ```

4. フロントエンドは通常、ホスト上でBunを使って起動します。

   ```sh
   cd UniQUE-Front
   bun install
   bun run dev
   ```

5. Compose上でフロントエンドも含めて確認する場合は、次を実行します。ソース変更は自動反映されます。

   ```sh
   docker compose --profile frontend up -d --build
   ```

6. phpMyAdminにアクセスしてUniQUE-DB/manual内のsqlファイルを順番に実行します。
   phpMyAdminのURLは `http://localhost:3001` です。
   また、デフォルトでは、DBの名前はdevdbです。

7. OIDCのAuthorization Code Flowを確認する場合は、テストクライアント用の環境ファイルも作成して起動します。

   ```sh
   cp dev/oidc-client/.env.example dev/oidc-client/.env
   docker compose --profile oidc up -d --build
   ```

   `http://localhost:3002` からログインを開始できます。

   プロトコルの自動確認は次で実行します。

   ```sh
   bun --cwd dev/oidc-client run test:oidc
   ```

   このテストはAuthorization Code Flow with PKCE、ID Token検証、UserInfo、Refresh Tokenローテーション、旧トークンの再利用拒否、RFC 7009のトークン失効を確認します。

### テスト用Compose環境

テスト用DBを毎回初期化してAuth/APIを起動するには、リポジトリルートから次を実行します。

```sh
./dev/test-build.sh
```

この環境は通常の開発DBとは分離されており、毎回マイグレーションとシードデータを適用します。フロントエンドは `http://localhost:13000`、Authは `http://localhost:18000`、APIは `http://localhost:18001` で利用できます。終了する場合は次を実行します。

```sh
docker compose --project-name unique-test --file compose.test.yaml down --volumes
```

### テストユーザー

上記の手順6でシードSQLを実行すると、開発用ユーザーが作成されます。

- 管理者ユーザー: `test` / `testpassword`
- 一般ユーザー: `test-user` / `testpassword`

### シードデータについて

認証情報は下記の通りです。

- 管理者ユーザー: `test` / `testpassword`
- 一般ユーザー: `test-user` / `testpassword`

### リリースとKubernetes

リリースは Conventional Commits と Release Please で管理します。Release PRを
マージすると `vX.Y.Z` タグ、GitHub Release、全サービスのコンテナイメージ、
OCI Helm Chartが自動的に作成・公開されます。サービス別タグは手動作成しません。

- [リリース手順](docs/releases.md)
- [Helm ChartによるKubernetesデプロイ](docs/kubernetes.md)
- [DB管理のアプリケーション設定](docs/application-settings.md)

## LICENSE

このプロジェクトは、Apache-2.0ライセンスの下で公開されています。詳しくは、LICENSEファイルをご覧ください。

## Super Thanks

このプロジェクトにおいて、大きな変化をもたらしてくださった方々です。
本当にありがとうございました。

- @sibapybot - サーバーを提供していただき、多くのアイデアを提供してくださいました。

その他すべてのコントリビューターおよびUniProjectメンバーに感謝します。

### 以前のリポジトリのコントリビューター

<a href="https://github.com/UniPro-tech/UniQUE-Auth/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=UniPro-tech/UniQUE-Auth" />
</a>

<a href="https://github.com/UniPro-tech/UniQUE-API/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=UniPro-tech/UniQUE-API" />
</a>

<a href="https://github.com/UniPro-tech/UniQUE-Front/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=UniPro-tech/UniQUE-Front" />
</a>

## Old Repositories

このリポジトリはmonorepoになる前の分離されたバージョンが存在します。
過去のバージョンを追うには下記リポジトリを参照してください。

- [UniQUE-Auth](https://github.com/UniPro-tech/UniQUE-Auth)
- [UniQUE-API](https://github.com/UniPro-tech/UniQUE-API)
- [UniQUE-Front](https://github.com/UniPro-tech/UniQUE-Front)
- [UniQUE-MailServer](https://github.com/UniPro-tech/UniQUE-MailServer)
- [UniQUE-DB](https://github.com/UniPro-tech/UniQUE-DB)
- [UniQUE-Kustomization](https://github.com/UniPro-tech/UniQUE-Kustomization)
