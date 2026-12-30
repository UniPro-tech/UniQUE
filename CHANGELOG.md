# Changelog

## [1.19.2](https://github.com/UniPro-tech/UniQUE/compare/v1.19.1...v1.19.2) (2026-12-30)


### Bug Fixes

* **deps:** update module github.com/gin-gonic/gin to v1.13.0 ([#228](https://github.com/UniPro-tech/UniQUE/issues/228)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([39523bc](https://github.com/UniPro-tech/UniQUE/commit/39523bc1c9d807a47a0a1e8c725e5d855b3dac52))
* **deps:** update module gorm.io/driver/mysql to v1.6.1 ([#229](https://github.com/UniPro-tech/UniQUE/issues/229)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([4367ccb](https://github.com/UniPro-tech/UniQUE/commit/4367ccb62b94fa904a6121ff2389deb13912327f))
* **README:** url miss ([@yuito-it](https://github.com/yuito-it)) ([3a68ea2](https://github.com/UniPro-tech/UniQUE/commit/3a68ea276de4db8f7bc8eebca230e52f12a27045))

## [1.19.1](https://github.com/UniPro-tech/UniQUE/compare/v1.19.0...v1.19.1) (2026-12-24)


### Bug Fixes

* Add LICENSE file ([@yuito-it](https://github.com/yuito-it)) ([98037d3](https://github.com/UniPro-tech/UniQUE/commit/98037d3862573afd44d8aa5be3d0fd2f49e30ba4))
* **deps:** update module github.com/disgoorg/disgo to v0.21.0 ([#219](https://github.com/UniPro-tech/UniQUE/issues/219)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([79eff84](https://github.com/UniPro-tech/UniQUE/commit/79eff8401acf5deb3d54b6e214d8e3b5301c0fd0))
* **deps:** update module github.com/go-sql-driver/mysql to v1.11.0 ([#195](https://github.com/UniPro-tech/UniQUE/issues/195)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([15c5eab](https://github.com/UniPro-tech/UniQUE/commit/15c5eab12bf8445526fb9b6729f872c8f5bc5b9a))
* **deps:** update module github.com/golang-jwt/jwt/v5 to v5.4.0 ([#197](https://github.com/UniPro-tech/UniQUE/issues/197)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([4a3e6cb](https://github.com/UniPro-tech/UniQUE/commit/4a3e6cb6f4f30480fbd9cb99b9843b449cf60c51))
* **deps:** update module golang.org/x/crypto to v0.60.0 ([#200](https://github.com/UniPro-tech/UniQUE/issues/200)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([ab8bb8b](https://github.com/UniPro-tech/UniQUE/commit/ab8bb8b2c052060fde26c741655d36fa6b98bb50))
* **deps:** update module golang.org/x/crypto to v0.61.0 ([#203](https://github.com/UniPro-tech/UniQUE/issues/203)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([cc59a00](https://github.com/UniPro-tech/UniQUE/commit/cc59a00753c2842095680245ec82e92678558b6c))
* **deps:** update module golang.org/x/crypto to v0.62.0 ([#207](https://github.com/UniPro-tech/UniQUE/issues/207)) ([@uniproject-renovate](https://github.com/uniproject-renovate)[bot]) ([9116c33](https://github.com/UniPro-tech/UniQUE/commit/9116c336c8d0607919c19abc3f3a7b411b256f27))

## [1.19.0](https://github.com/UniPro-tech/UniQUE/compare/v1.18.0...v1.19.0) (2026-11-27)


### Features

* 構造化ログの統一と request_id / trace_id の伝播 ([#194](https://github.com/UniPro-tech/UniQUE/issues/194)) ([e1361ce](https://github.com/UniPro-tech/UniQUE/commit/e1361ce2df4e38a803fc1dffbf526c640fd93516))


### Bug Fixes

* **deps:** update module github.com/go-sql-driver/mysql to v1.10.2 ([#188](https://github.com/UniPro-tech/UniQUE/issues/188)) ([b413890](https://github.com/UniPro-tech/UniQUE/commit/b413890de962f4b2b4b80a4d902285cf19179cac))
* **deps:** update module golang.org/x/crypto to v0.59.0 ([#183](https://github.com/UniPro-tech/UniQUE/issues/183)) ([5903de2](https://github.com/UniPro-tech/UniQUE/commit/5903de2319caee60b875d365e920ab88105c1394))

## [1.18.0](https://github.com/UniPro-tech/UniQUE/compare/v1.17.8...v1.18.0) (2026-11-07)


### Features

* 認可コードの有効期限を設定するためのフィールドを追加 ([#177](https://github.com/UniPro-tech/UniQUE/issues/177)) ([f49c382](https://github.com/UniPro-tech/UniQUE/commit/f49c382fc681ee04c7b2c36b1c1fdd438234226f))


### Bug Fixes

* 乱数生成にcrypto/randを使用するように変更 ([#178](https://github.com/UniPro-tech/UniQUE/issues/178)) ([87fa1f7](https://github.com/UniPro-tech/UniQUE/commit/87fa1f70eb9ba41468397790035d2562218c974f))

## [1.17.8](https://github.com/UniPro-tech/UniQUE/compare/v1.17.7...v1.17.8) (2026-11-07)


### Bug Fixes

* codeの有効期限がRFCに準拠するように修正 ([#170](https://github.com/UniPro-tech/UniQUE/issues/170)) ([558299e](https://github.com/UniPro-tech/UniQUE/commit/558299ed653326cc0d68806ba7b1cdc4672d2983))
* disgoおよびgodaveのバージョンを更新し、compressのバージョンを最新に変更 ([414d3e5](https://github.com/UniPro-tech/UniQUE/commit/414d3e514e3fb1f3587044826969148c11a2a43a))

## [1.17.7](https://github.com/UniPro-tech/UniQUE/compare/v1.17.6...v1.17.7) (2026-10-22)


### Bug Fixes

* **auth:** 認証処理の不具合を修正 ([a1395a6](https://github.com/UniPro-tech/UniQUE/commit/a1395a6ca506942379c230995367d5cc065ac388))

## [1.17.6](https://github.com/UniPro-tech/UniQUE/compare/v1.17.5...v1.17.6) (2026-10-20)


### Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.58.0 ([#155](https://github.com/UniPro-tech/UniQUE/issues/155)) ([d96cb47](https://github.com/UniPro-tech/UniQUE/commit/d96cb47461335fb1cbfab434efa5366f061e870e))
* **security:** パスワードもしくはユーザー名が入力されていない場合はその時点でinvalid_credentialとして処理する ([c1322be](https://github.com/UniPro-tech/UniQUE/commit/c1322be3fa671ed602519bf8c5831ecbe80bf006))

## [1.17.5](https://github.com/UniPro-tech/UniQUE/compare/v1.17.4...v1.17.5) (2026-10-03)


### Bug Fixes

* migration-job.yamlとworkloads.yamlにargocdのsync-waveアノテーションを追加 ([a4e2bdb](https://github.com/UniPro-tech/UniQUE/commit/a4e2bdb7072d88598623f05ab11cd221b0d22de0))
* services.yamlでmysqlサービスの条件式を修正 ([b988b62](https://github.com/UniPro-tech/UniQUE/commit/b988b6245689d53e844c0b27c797e2d827d9e8a9))

## [1.17.4](https://github.com/UniPro-tech/UniQUE/compare/v1.17.3...v1.17.4) (2026-10-03)


### Bug Fixes

* DockerfileでCGO_ENABLEDを環境変数として設定 ([c259010](https://github.com/UniPro-tech/UniQUE/commit/c259010a5cb81b3e2b226572478a5b642d68690c))
* Dockerfileでのビルド環境変数をARGに変更 ([f03f2d2](https://github.com/UniPro-tech/UniQUE/commit/f03f2d22ec3713fca9529f9d7e0e12edbb867bbf))
* 不要な環境変数設定を削除 ([273a91c](https://github.com/UniPro-tech/UniQUE/commit/273a91cdef7bc8941025bd8924e6bf1f9fb567f8))

## [1.17.3](https://github.com/UniPro-tech/UniQUE/compare/v1.17.2...v1.17.3) (2026-10-02)


### Bug Fixes

* スクリプトの初期化処理でディレクトリ作成を追加 ([73c13e0](https://github.com/UniPro-tech/UniQUE/commit/73c13e0c7c97a2fb8df0c4b529f125aac706a09c))

## [1.17.2](https://github.com/UniPro-tech/UniQUE/compare/v1.17.1...v1.17.2) (2026-10-02)


### Bug Fixes

* レジストリをregistry.uniproject.jpからghcr.ioに変更 ([1bb3c59](https://github.com/UniPro-tech/UniQUE/commit/1bb3c599a1a29283503104ec5fdd4f5d766ebb48))

## [1.17.1](https://github.com/UniPro-tech/UniQUE/compare/v1.17.0...v1.17.1) (2026-10-02)


### Bug Fixes

* **chore:** ciの権限の設定ミスを修正 ([00452f3](https://github.com/UniPro-tech/UniQUE/commit/00452f306e053ef514738287f26861aac55179f9))
* レジストリをghcr.ioに変更 ([77c30a2](https://github.com/UniPro-tech/UniQUE/commit/77c30a2464ae608a0f1df08d37f5a102a50ca7d7))

## [1.17.0](https://github.com/UniPro-tech/UniQUE/compare/v1.17.0...v1.17.0) (2026-10-02)


### ⚠ BREAKING CHANGES

* **deploy:** environment variables are deprecated.

### Features

* **deploy:** Migrate deployment to Helm and store application settings in database ([#137](https://github.com/UniPro-tech/UniQUE/issues/137)) ([e064463](https://github.com/UniPro-tech/UniQUE/commit/e064463a673943641a4bc807b94825ba9aeeafcf))
* Discord通知機能を追加 ([#134](https://github.com/UniPro-tech/UniQUE/issues/134)) ([e825dd2](https://github.com/UniPro-tech/UniQUE/commit/e825dd2de93734fbf124e8e6a3f8e699a93eef42))
* **frontend:** Discordアカウントを承認画面に表示 ([#133](https://github.com/UniPro-tech/UniQUE/issues/133)) ([0234cb9](https://github.com/UniPro-tech/UniQUE/commit/0234cb9ae4f7d176c1b6ffa26b82854968459966))
* **tests:** add unit tests for toCamelcase and toSnakecase functions ([#136](https://github.com/UniPro-tech/UniQUE/issues/136)) ([25a3911](https://github.com/UniPro-tech/UniQUE/commit/25a3911c8884714017fb5d5ff5d9c1ac88ab3433))
* ウェルカムメッセージの内容を更新し、リンクを追加 ([5c53ce2](https://github.com/UniPro-tech/UniQUE/commit/5c53ce2fcc4681b25612ab9856a7b846816f435b))
* フォームの状態管理を追加して認証部分に関わる処理を強化 ([#44](https://github.com/UniPro-tech/UniQUE/issues/44)) ([0a97775](https://github.com/UniPro-tech/UniQUE/commit/0a97775a9761919b06b43c7912a2ebbbad179936))
* メールの確認を促すようにする ([54051b0](https://github.com/UniPro-tech/UniQUE/commit/54051b0da83cab31c5d9d8642cc54ab5aad71e56))
* 利用規約を書き込めるようにする ([#45](https://github.com/UniPro-tech/UniQUE/issues/45)) ([9c60074](https://github.com/UniPro-tech/UniQUE/commit/9c60074400bb703640244c6e68ab34ff3fbf63df))
* 新しいマイグレーションファイルを追加し、`authorization_requests`テーブルの`state`カラムの型を変更 ([9c36ae4](https://github.com/UniPro-tech/UniQUE/commit/9c36ae4b74de281a86f804012361432ec7ff4c14))


### Bug Fixes

* add section name to httproute ([b16df0b](https://github.com/UniPro-tech/UniQUE/commit/b16df0bbb72f40a1a6fd70eb776ddd1bbb4ca36e))
* biomeschemaのバージョンを2.4.4から2.4.11に更新 ([6a6bef8](https://github.com/UniPro-tech/UniQUE/commit/6a6bef8a5b160ab902da023f9ab54b0064a7238c))
* **db:** DBのスキーマの不整合を修正 ([#110](https://github.com/UniPro-tech/UniQUE/issues/110)) ([33ae037](https://github.com/UniPro-tech/UniQUE/commit/33ae0374c9d28910addf6653f45b205dc17d8f38))
* dbスキーマのミスを修正 ([3ea9479](https://github.com/UniPro-tech/UniQUE/commit/3ea9479471fa723a9e175e5df4660cac5ddd6cff))
* **deps:** update material-ui monorepo to v9 (major) ([#22](https://github.com/UniPro-tech/UniQUE/issues/22)) ([136d711](https://github.com/UniPro-tech/UniQUE/commit/136d7118c03ee93a0f404c440693c6a479e402b1))
* **deps:** update module github.com/disgoorg/disgo to v0.19.6 ([#89](https://github.com/UniPro-tech/UniQUE/issues/89)) ([5177b7d](https://github.com/UniPro-tech/UniQUE/commit/5177b7da3a7c7ddbe60e931622aa0d3a4838ea98))
* **deps:** update module github.com/go-sql-driver/mysql to v1.10.0 ([#60](https://github.com/UniPro-tech/UniQUE/issues/60)) ([7147de9](https://github.com/UniPro-tech/UniQUE/commit/7147de9b3c68c79e7f9f4d86b5ded2cd1faf69e3))
* **deps:** update module github.com/go-sql-driver/mysql to v1.10.1 ([#125](https://github.com/UniPro-tech/UniQUE/issues/125)) ([4b0bceb](https://github.com/UniPro-tech/UniQUE/commit/4b0bcebf68ba8e91cd418516a51e0da759e5cbe3))
* **deps:** update module github.com/oklog/ulid to v2 ([#15](https://github.com/UniPro-tech/UniQUE/issues/15)) ([8f62c34](https://github.com/UniPro-tech/UniQUE/commit/8f62c345ddad3b43a027fa0df78f8649ec1b99d0))
* **deps:** update module github.com/oklog/ulid to v2 ([#76](https://github.com/UniPro-tech/UniQUE/issues/76)) ([3ca8cf9](https://github.com/UniPro-tech/UniQUE/commit/3ca8cf99b8209f5e6d7b8bd1546150b3b16d6ca5))
* **deps:** update module github.com/oklog/ulid/v2 to v2.1.2 ([#126](https://github.com/UniPro-tech/UniQUE/issues/126)) ([1c553ae](https://github.com/UniPro-tech/UniQUE/commit/1c553ae3178f9053db6d5c6c1b890270c43c56b2))
* **deps:** update module github.com/swaggo/files to v2 ([#16](https://github.com/UniPro-tech/UniQUE/issues/16)) ([acd7a45](https://github.com/UniPro-tech/UniQUE/commit/acd7a45579abff1a78e3657fa9e2e919f68b91dc))
* **deps:** update module golang.org/x/crypto to v0.53.0 ([#61](https://github.com/UniPro-tech/UniQUE/issues/61)) ([0529e59](https://github.com/UniPro-tech/UniQUE/commit/0529e597221863549f9461a622de9dd990f84a74))
* **deps:** update module golang.org/x/crypto to v0.54.0 ([#107](https://github.com/UniPro-tech/UniQUE/issues/107)) ([0f0887d](https://github.com/UniPro-tech/UniQUE/commit/0f0887df670dfb6313850fa150f72b671b9e5c74))
* **deps:** update module golang.org/x/crypto to v0.57.0 ([#129](https://github.com/UniPro-tech/UniQUE/issues/129)) ([ba07822](https://github.com/UniPro-tech/UniQUE/commit/ba0782213920fa09536b3c71013bca8a19e37080))
* **deps:** update module gorm.io/gen to v0.3.28 ([#86](https://github.com/UniPro-tech/UniQUE/issues/86)) ([13ce51d](https://github.com/UniPro-tech/UniQUE/commit/13ce51d5603622ebe05bc492c86f20ab8f2d0c92))
* **deps:** update module gorm.io/gen to v0.3.29 ([#127](https://github.com/UniPro-tech/UniQUE/issues/127)) ([a014c21](https://github.com/UniPro-tech/UniQUE/commit/a014c21bf6c6bcea2c87f9e2d82cdbcc150baea3))
* **deps:** update module gorm.io/gorm to v1.31.2 ([#97](https://github.com/UniPro-tech/UniQUE/issues/97)) ([03e596b](https://github.com/UniPro-tech/UniQUE/commit/03e596bdc663f7705fb5b9832d997c7aa990a076))
* DiscordAPIのバージョンを固定 ([5b9a545](https://github.com/UniPro-tech/UniQUE/commit/5b9a5457e657d3a05ed687e0c59dfff04e5014e0))
* ExternalIDはlistできるようにする ([d415704](https://github.com/UniPro-tech/UniQUE/commit/d4157043899d412d015964404b55a28e6cadbb62))
* handle nil expiration in refresh token grant validation ([baf495b](https://github.com/UniPro-tech/UniQUE/commit/baf495bd59840e9ba7ec191549bad9192befbea4))
* idを事前に確定させてバグを修正 ([898e554](https://github.com/UniPro-tech/UniQUE/commit/898e5545db8ff76131d0f5a48a5e645692a68cc6))
* namespace miss ([ef5be2d](https://github.com/UniPro-tech/UniQUE/commit/ef5be2d28b3d2a9438da3f0c48c321dbe8520adb))
* preserve pending email verification ([#135](https://github.com/UniPro-tech/UniQUE/issues/135)) ([38ceb8c](https://github.com/UniPro-tech/UniQUE/commit/38ceb8c34240e8167b38f8eda970c6d01d75b2d2))
* セキュリティヘッダーを追加 ([#46](https://github.com/UniPro-tech/UniQUE/issues/46)) ([e46972c](https://github.com/UniPro-tech/UniQUE/commit/e46972ca0199ebecf3da5560eb883c2563d0552f))
* ユーザーリストにEmailVerifiedフィールドを追加 ([#27](https://github.com/UniPro-tech/UniQUE/issues/27)) ([d77f3cc](https://github.com/UniPro-tech/UniQUE/commit/d77f3cca06e62c36177bd5ad4f6fe44af96015aa))
* 時間軸の補正 ([#63](https://github.com/UniPro-tech/UniQUE/issues/63)) ([84e4003](https://github.com/UniPro-tech/UniQUE/commit/84e40036cdaa5fa538fe1357544fd979ce1a547e))
* 権限に関するミスを修正 ([#80](https://github.com/UniPro-tech/UniQUE/issues/80)) ([330e611](https://github.com/UniPro-tech/UniQUE/commit/330e611b790c9255d07d72460c4f933ef1c30b4b))
* 管理者である場合は自分のパスワードでもcurrentなしでリセットできるように判定ロジックを修正 ([e1bd35a](https://github.com/UniPro-tech/UniQUE/commit/e1bd35af331c6d5e7c242673fd8306ef7d70234d))
* 認証コードの連結方法のミスを修正 ([#113](https://github.com/UniPro-tech/UniQUE/issues/113)) ([384bbed](https://github.com/UniPro-tech/UniQUE/commit/384bbeddd8e90a576b3e8237f763754a81e0b391))


### Miscellaneous Chores

* force initial release version ([f050592](https://github.com/UniPro-tech/UniQUE/commit/f0505927539bb2b699d406640246c68971ed0ad8))

## Changelog

All notable changes to UniQUE are documented in this file. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Release Please updates this file from Conventional Commit messages when it
prepares a release pull request.
