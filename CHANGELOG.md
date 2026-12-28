# Changelog

## [0.1.0-beta.6](https://github.com/go-feature-flag/studio/compare/v0.1.0-beta.5...v0.1.0-beta.6) (2026-12-28)


### 🚀 New Features

* add a relay proxy with demo data to the root compose.yaml ([#165](https://github.com/go-feature-flag/studio/issues/165)) ([976235a](https://github.com/go-feature-flag/studio/commit/976235afde3adbb79e21e5474b54ac33ca9e4766))


### 🐛 Bug Fixes

* create flags with "enable on save" off disabled in one request (adds optional "disabled" on flag create) ([#185](https://github.com/go-feature-flag/studio/issues/185)) ([c795569](https://github.com/go-feature-flag/studio/commit/c795569bb7226b2a7c588e517fd7ff0e9014d75a)), refs [#170](https://github.com/go-feature-flag/studio/issues/170)
* **server:** keep at least one company and team admin under concurrent changes ([#186](https://github.com/go-feature-flag/studio/issues/186)) ([91fcc90](https://github.com/go-feature-flag/studio/commit/91fcc904699b63dfe10eb53eeac6d351e7033616))
* **server:** return 409 when two first companies are created at once in mono company mode ([#187](https://github.com/go-feature-flag/studio/issues/187)) ([806d227](https://github.com/go-feature-flag/studio/commit/806d227f81010bac3c25356d067aafb00b8f0871))
* **server:** validate scheduled rollout steps the way GO Feature Flag applies them ([#183](https://github.com/go-feature-flag/studio/issues/183)) ([e471f3d](https://github.com/go-feature-flag/studio/commit/e471f3d736d8b57aa27ddcaff66f79dbb2bd3195))
* **webui:** move focus like the browser when Tab closes a dropdown menu ([#192](https://github.com/go-feature-flag/studio/issues/192)) ([496eadb](https://github.com/go-feature-flag/studio/commit/496eadbf55aedd8ac00f36e263cb3988eb3c826f)), refs [#178](https://github.com/go-feature-flag/studio/issues/178)
* **webui:** name flags beyond the first 200 in the audit log and "Recently edited" ([#188](https://github.com/go-feature-flag/studio/issues/188)) ([048b4c9](https://github.com/go-feature-flag/studio/commit/048b4c9ed935a0ab30c5dbf6d494ac645a4f9464)), refs [#173](https://github.com/go-feature-flag/studio/issues/173)
* **webui:** stop code samples from sending the API key to api.gofeatureflag.io ([#184](https://github.com/go-feature-flag/studio/issues/184)) ([48f96b6](https://github.com/go-feature-flag/studio/commit/48f96b650844790d76adae5c7b6898f7620d74cc))


### 🔧 Chores

* **ci:** bump actions/setup-node ([#203](https://github.com/go-feature-flag/studio/issues/203)) ([e195959](https://github.com/go-feature-flag/studio/commit/e19595956612a4af8fde14518f0005caaffbcc14))
* **ci:** bump amannn/action-semantic-pull-request ([#195](https://github.com/go-feature-flag/studio/issues/195)) ([d201433](https://github.com/go-feature-flag/studio/commit/d201433c55fbc8771219a10743187b2829b0c992))
* **ci:** bump marocchino/sticky-pull-request-comment ([#217](https://github.com/go-feature-flag/studio/issues/217)) ([3f5e346](https://github.com/go-feature-flag/studio/commit/3f5e346ff345c4353a3a5677b3203f55ab9f6baf))
* **ci:** bump the actions-minor-and-patch group with 2 updates ([#216](https://github.com/go-feature-flag/studio/issues/216)) ([073b390](https://github.com/go-feature-flag/studio/commit/073b390aad2055686cc89d8fedd800bfb1076db5))
* **ci:** bump the actions-minor-and-patch group with 2 updates ([#222](https://github.com/go-feature-flag/studio/issues/222)) ([5e50988](https://github.com/go-feature-flag/studio/commit/5e509888b1e1f322d83361a12fad528ad0628e90))
* **server:** bump github.com/go-viper/mapstructure/v2 ([#221](https://github.com/go-feature-flag/studio/issues/221)) ([785fd4b](https://github.com/go-feature-flag/studio/commit/785fd4bdeda0edee585e7e10d1e263178d6afc2c))
* **server:** bump go directive from 1.26.11 to 1.26.12 ([#211](https://github.com/go-feature-flag/studio/issues/211)) ([cc764bc](https://github.com/go-feature-flag/studio/commit/cc764bcee104c0fd4d8e731743d9b3b71b410542))
* **server:** bump the go-minor-and-patch group ([#194](https://github.com/go-feature-flag/studio/issues/194)) ([d9dfcce](https://github.com/go-feature-flag/studio/commit/d9dfcced10cff8947b021ba0cf7cd77111eb9be1))
* **server:** bump the go-minor-and-patch group ([#204](https://github.com/go-feature-flag/studio/issues/204)) ([1f699d9](https://github.com/go-feature-flag/studio/commit/1f699d961f34c2e7069b1a9516f8c32a8c43fde8))
* **server:** bump the go-minor-and-patch group ([#215](https://github.com/go-feature-flag/studio/issues/215)) ([98d06d6](https://github.com/go-feature-flag/studio/commit/98d06d6a306241ef1a33ea375901babaefb1edcd))
* **webui:** bump @eslint/js from 9.39.4 to 9.39.5 in /webui ([#210](https://github.com/go-feature-flag/studio/issues/210)) ([660c9bc](https://github.com/go-feature-flag/studio/commit/660c9bcb2fc9f38e5509ae3db7d6f9d5cdc9ebe3))
* **webui:** bump @testing-library/jest-dom in /webui ([#197](https://github.com/go-feature-flag/studio/issues/197)) ([d27b185](https://github.com/go-feature-flag/studio/commit/d27b1854ac2c5327e397bff6c11f943251e1224d))
* **webui:** bump @typescript-eslint/eslint-plugin in /webui ([#200](https://github.com/go-feature-flag/studio/issues/200)) ([3b09245](https://github.com/go-feature-flag/studio/commit/3b09245555a391478b6d197503477be0a14b11ba))
* **webui:** bump lucide-react from 0.487.0 to 1.88.0 in /webui ([#201](https://github.com/go-feature-flag/studio/issues/201)) ([b9f1458](https://github.com/go-feature-flag/studio/commit/b9f1458a31ee19a3629f7e596cb33d0df300081b))
* **webui:** bump react-querybuilder from 7.7.1 to 8.29.0 in /webui ([#199](https://github.com/go-feature-flag/studio/issues/199)) ([1a59ae1](https://github.com/go-feature-flag/studio/commit/1a59ae1b7c370353281e85c66b01aa474e8220a0))
* **webui:** bump the npm-minor-and-patch group ([#196](https://github.com/go-feature-flag/studio/issues/196)) ([3742b1c](https://github.com/go-feature-flag/studio/commit/3742b1c94e11187c975ee696ed4decb50d66eec4))
* **webui:** bump the npm-minor-and-patch group ([#205](https://github.com/go-feature-flag/studio/issues/205)) ([4b02811](https://github.com/go-feature-flag/studio/commit/4b028110577786b0d5a66c7f129c79035a2f031c))
* **webui:** bump the npm-minor-and-patch group ([#218](https://github.com/go-feature-flag/studio/issues/218)) ([99bc51e](https://github.com/go-feature-flag/studio/commit/99bc51e485fade47f2290f3b48bf932650d790a9))
* **webui:** run CI builds and tests in parallel ([#202](https://github.com/go-feature-flag/studio/issues/202)) ([4b4d58e](https://github.com/go-feature-flag/studio/commit/4b4d58ea6c8fbe7f5a1c9d123f1ac6387065d50e))


### 📚 Documentation

* refresh AGENTS.md for beta compatibility rules ([#166](https://github.com/go-feature-flag/studio/issues/166)) ([67a0f6c](https://github.com/go-feature-flag/studio/commit/67a0f6cd225d9e4a2e58fde76c6c5b1698acb54e))

## [0.1.0-beta.5](https://github.com/go-feature-flag/studio/compare/v0.1.0-beta.4...v0.1.0-beta.5) (2026-12-01)


### 🚀 New Features

* **config:** add server.defaultTrackEvents for new flags ([#153](https://github.com/go-feature-flag/studio/issues/153)) ([3b229d0](https://github.com/go-feature-flag/studio/commit/3b229d00e518b2c115de589d5aa1a6cab0e9e62b))
* configure relay proxy exporters per flagset ([#151](https://github.com/go-feature-flag/studio/issues/151)) ([d52ef45](https://github.com/go-feature-flag/studio/commit/d52ef453197ade15256e9050e903ed83b68c4f75))


### 🐛 Bug Fixes

* **release:** rename goff-studio binary to go-feature-flag-studio ([#143](https://github.com/go-feature-flag/studio/issues/143)) ([b03bec0](https://github.com/go-feature-flag/studio/commit/b03bec08d2b3a93a358cff36be64ae312a62c39f))
* **scripts:** print dev URLs from the configured OIDC callback ([#148](https://github.com/go-feature-flag/studio/issues/148)) ([749c7de](https://github.com/go-feature-flag/studio/commit/749c7de38f9c7a77209f5617e3d4eaf2cb7b194d))
* **server:** derive shutdown contexts from run's ctx ([#144](https://github.com/go-feature-flag/studio/issues/144)) ([4f521f9](https://github.com/go-feature-flag/studio/commit/4f521f931622ef7e52f148382c600749585b8861))
* **webui:** sort audit-log actors with localeCompare ([#145](https://github.com/go-feature-flag/studio/issues/145)) ([e36f632](https://github.com/go-feature-flag/studio/commit/e36f632563a878202d408a0d4a4d9d9366728ae9))


### 🔧 Chores

* **ci:** bump amannn/action-semantic-pull-request ([#157](https://github.com/go-feature-flag/studio/issues/157)) ([c013c11](https://github.com/go-feature-flag/studio/commit/c013c119bd43810cdb687a4886d869558ff2748c))
* **ci:** run release snapshot only on release-please PRs ([#139](https://github.com/go-feature-flag/studio/issues/139)) ([557ef60](https://github.com/go-feature-flag/studio/commit/557ef60429841405da36bacb27a756b9cc0c24b1))
* **scripts:** use [[ for bash conditionals ([#147](https://github.com/go-feature-flag/studio/issues/147)) ([e85f850](https://github.com/go-feature-flag/studio/commit/e85f8500a3a20c129956f8a28522298441cd1f60))
* **server:** bump github.com/labstack/echo/v5 ([#156](https://github.com/go-feature-flag/studio/issues/156)) ([911a2dc](https://github.com/go-feature-flag/studio/commit/911a2dcf8afb19df291dc5f17914d966bd91dfb3))
* **server:** bump go directive from 1.26.9 to 1.26.11 ([#154](https://github.com/go-feature-flag/studio/issues/154)) ([9d3a46f](https://github.com/go-feature-flag/studio/commit/9d3a46f239f36eb0d1c38386172cfd6bc75e99c1))
* **server:** bump postgres in /server/management ([#155](https://github.com/go-feature-flag/studio/issues/155)) ([2ecd119](https://github.com/go-feature-flag/studio/commit/2ecd1191ddd1c845c4a8dd6b237d33832893f7c6))
* **webui:** bump @hookform/resolvers from 5.2.2 to 7.0.8 in /webui ([#162](https://github.com/go-feature-flag/studio/issues/162)) ([034e470](https://github.com/go-feature-flag/studio/commit/034e470f94a862fb4f1c900c093537a1293b24fd))
* **webui:** bump @typescript-eslint/parser in /webui ([#159](https://github.com/go-feature-flag/studio/issues/159)) ([d64005e](https://github.com/go-feature-flag/studio/commit/d64005ebaf83b126e31d2c55bfe89b1f44f48fca))
* **webui:** bump globals from 16.5.0 to 17.14.0 in /webui ([#160](https://github.com/go-feature-flag/studio/issues/160)) ([33e971e](https://github.com/go-feature-flag/studio/commit/33e971edad8070e40a46b3f3c56cd961c789e999))
* **webui:** bump i18next from 26.2.0 to 27.2.6 in /webui ([#164](https://github.com/go-feature-flag/studio/issues/164)) ([755c72a](https://github.com/go-feature-flag/studio/commit/755c72a57c2ec0bbfa7b2700eb04a219f376b1d6))
* **webui:** bump react-i18next from 17.0.8 to 17.1.13 in /webui ([#163](https://github.com/go-feature-flag/studio/issues/163)) ([6ef882e](https://github.com/go-feature-flag/studio/commit/6ef882ea3091d3fd47d2090dac95609297288a4f))
* **webui:** bump the npm-minor-and-patch group ([#158](https://github.com/go-feature-flag/studio/issues/158)) ([78b0c39](https://github.com/go-feature-flag/studio/commit/78b0c390b6aa24a8d84feecd13665a7b1802f6b4))
* **webui:** bump zod from 3.25.76 to 4.6.7 in /webui ([#161](https://github.com/go-feature-flag/studio/issues/161)) ([b215e81](https://github.com/go-feature-flag/studio/commit/b215e81123f40fbafc5ed0d0630240f551b6912a))
* **webui:** prune unused translations and brand link previews ([#150](https://github.com/go-feature-flag/studio/issues/150)) ([dc64496](https://github.com/go-feature-flag/studio/commit/dc644967e1b37212e63e2aec092bb787922024ef))
* **webui:** use Number.NaN and Number.parseInt ([#146](https://github.com/go-feature-flag/studio/issues/146)) ([af763b8](https://github.com/go-feature-flag/studio/commit/af763b82c0f709488fe5dfdd7c1493fa9f228241))


### 📚 Documentation

* Fix Greptile badge link in README ([7c4c427](https://github.com/go-feature-flag/studio/commit/7c4c427697a195468957549ce0a0fc0893950e3a))


### ⚙️ CI/CD

* add weekly workflow to bump the go directive in go.mod ([#140](https://github.com/go-feature-flag/studio/issues/140)) ([aa13d66](https://github.com/go-feature-flag/studio/commit/aa13d66314da782e693ea60a918736838df4c122))
* audit GitHub Actions workflows with zizmor ([#142](https://github.com/go-feature-flag/studio/issues/142)) ([930d8fc](https://github.com/go-feature-flag/studio/commit/930d8fcdfb7f327574ad6b8e36d91c7e35b301de))
* **webui:** fail lint on untranslated UI text ([#149](https://github.com/go-feature-flag/studio/issues/149)) ([91d0427](https://github.com/go-feature-flag/studio/commit/91d04275e3add2133e39ff62743f48991edd5150))

## [0.1.0-beta.4](https://github.com/go-feature-flag/studio/compare/v0.1.0-beta.3...v0.1.0-beta.4) (2026-11-29)


### 🚀 New Features

* add root compose.yaml to try Studio with one command ([#134](https://github.com/go-feature-flag/studio/issues/134)) ([6b3cde3](https://github.com/go-feature-flag/studio/commit/6b3cde3e00aecd78912107270ad2f2ac8c29e276))
* **release:** publish a Homebrew cask and Scoop manifest ([#138](https://github.com/go-feature-flag/studio/issues/138)) ([613682e](https://github.com/go-feature-flag/studio/commit/613682e7993d9f782584a80fcaa319dc6170fddd))


### 🔧 Chores

* sync Docker Hub README tags with release-please ([#136](https://github.com/go-feature-flag/studio/issues/136)) ([1558cd8](https://github.com/go-feature-flag/studio/commit/1558cd8f3ba6866813fc26abd3b5b70179626859))

## [0.1.0-beta.3](https://github.com/go-feature-flag/studio/compare/v0.1.0-beta.2...v0.1.0-beta.3) (2026-11-29)


### 🐛 Bug Fixes

* **release:** use a personal token for Docker Hub README sync ([#132](https://github.com/go-feature-flag/studio/issues/132)) ([ef2c752](https://github.com/go-feature-flag/studio/commit/ef2c752ca22a9d7d7294227404ad0b22135181c8))

## [0.1.0-beta.2](https://github.com/go-feature-flag/studio/compare/v0.1.0-beta.1...v0.1.0-beta.2) (2026-11-29)


### ⚠ BREAKING CHANGES

* **server:** rename config env var prefix to GOFF_STUDIO_ ([#129](https://github.com/go-feature-flag/studio/issues/129))

### 🚀 New Features

* **release:** sync Docker Hub README on release ([#130](https://github.com/go-feature-flag/studio/issues/130)) ([909c227](https://github.com/go-feature-flag/studio/commit/909c2279237c4a851f119470e0285c93a6aa354d))
* **server:** rename config env var prefix to GOFF_STUDIO_ ([#129](https://github.com/go-feature-flag/studio/issues/129)) ([955cedd](https://github.com/go-feature-flag/studio/commit/955cedde069e43f0c93c70d4d74a2eb17b84b32f))

## 0.1.0-beta.1 (2026-11-29)


### 🚀 New Features

* add a relay proxy configuration tab to the company page ([#74](https://github.com/go-feature-flag/studio/issues/74)) ([34768e8](https://github.com/go-feature-flag/studio/commit/34768e83255f9898e0f32fa8686219bf476dbe3d))
* automate releases with release-please and report the version in /health ([#122](https://github.com/go-feature-flag/studio/issues/122)) ([1733e63](https://github.com/go-feature-flag/studio/commit/1733e63320041f055cc2cc3a0348ec2301d07f96))
* configure relay proxy notifiers per flagset ([#91](https://github.com/go-feature-flag/studio/issues/91)) ([6d17d41](https://github.com/go-feature-flag/studio/commit/6d17d415915c6b2534353a2fbc79004d03c2c72e))
* let relay proxies load their flagsets from Studio ([#106](https://github.com/go-feature-flag/studio/issues/106)) ([be4437c](https://github.com/go-feature-flag/studio/commit/be4437c7dda0e39e34f5064721c204592eac9976))
* relay proxy settings and a single save bar on the flagset settings page ([#89](https://github.com/go-feature-flag/studio/issues/89)) ([b8313f6](https://github.com/go-feature-flag/studio/commit/b8313f6f11c7ec4ab88557f28229a0b9cf107d31))
* **server:** add /ready readiness probe that pings the database ([#118](https://github.com/go-feature-flag/studio/issues/118)) ([607b1a3](https://github.com/go-feature-flag/studio/commit/607b1a3bf1b91ca3abd7afcb3b285255d6462ad3))
* **server:** API response models ([#12](https://github.com/go-feature-flag/studio/issues/12)) ([029ee2f](https://github.com/go-feature-flag/studio/commit/029ee2f7d2d792d864c7fb5c05284c46c3cb65ec))
* **server:** audit repository ([#22](https://github.com/go-feature-flag/studio/issues/22)) ([479a99d](https://github.com/go-feature-flag/studio/commit/479a99db09510c1ae023bbdf330557283c558481))
* **server:** audit service ([#28](https://github.com/go-feature-flag/studio/issues/28)) ([d531ee6](https://github.com/go-feature-flag/studio/commit/d531ee6c8c4e556c12bef22c1d28cf1f696a8855))
* **server:** auth handler ([#39](https://github.com/go-feature-flag/studio/issues/39)) ([0906b56](https://github.com/go-feature-flag/studio/commit/0906b56f986fee8e5be0f36d010f7620f1d4a655))
* **server:** auth middleware ([#34](https://github.com/go-feature-flag/studio/issues/34)) ([66ace35](https://github.com/go-feature-flag/studio/commit/66ace35ed36b3bdae6a8529bcd1fcaa0c5e529cd))
* **server:** auth service (OIDC + JWT) ([#30](https://github.com/go-feature-flag/studio/issues/30)) ([8f5e951](https://github.com/go-feature-flag/studio/commit/8f5e951a3e99115689a10f57e6b9a140bc61a854))
* **server:** company handler ([#40](https://github.com/go-feature-flag/studio/issues/40)) ([8873e3c](https://github.com/go-feature-flag/studio/commit/8873e3ca897dcc33e1dfe6b1bbce1c349a0ffb5d))
* **server:** company repository ([#20](https://github.com/go-feature-flag/studio/issues/20)) ([dabf9b6](https://github.com/go-feature-flag/studio/commit/dabf9b63b34a9a00210ce2c7db8cb95931b3787a))
* **server:** company service ([#27](https://github.com/go-feature-flag/studio/issues/27)) ([c96d122](https://github.com/go-feature-flag/studio/commit/c96d1224be62fc63b0f66f2f7362e05a317b875e))
* **server:** config loading ([#10](https://github.com/go-feature-flag/studio/issues/10)) ([ee879db](https://github.com/go-feature-flag/studio/commit/ee879db0ac7131e3e96e51c8400cf9328e9dedfd))
* **server:** config validation ([#11](https://github.com/go-feature-flag/studio/issues/11)) ([ed99045](https://github.com/go-feature-flag/studio/commit/ed990452015adf9004e6ba19547fc06516df3c66))
* **server:** DB pool, Postgres test harness, user repo ([#19](https://github.com/go-feature-flag/studio/issues/19)) ([ba3a7ad](https://github.com/go-feature-flag/studio/commit/ba3a7add9d21a75a9ee90dcfd79c150174cb4a2d))
* **server:** embed the web UI and ship binaries and images with GoReleaser ([#120](https://github.com/go-feature-flag/studio/issues/120)) ([f4840ec](https://github.com/go-feature-flag/studio/commit/f4840ece8fb5a9ab91cd259e9451989cd64d5b80))
* **server:** expose who last changed a flag as metadata.updatedBy ([#97](https://github.com/go-feature-flag/studio/issues/97)) ([ca0dde3](https://github.com/go-feature-flag/studio/commit/ca0dde35ef13dfcdbc35d25fefc707e729c9ad9a))
* **server:** flag and audit handlers ([#43](https://github.com/go-feature-flag/studio/issues/43)) ([6b30245](https://github.com/go-feature-flag/studio/commit/6b30245c33c5df6c1c2d9bea063ce2a8a5f370e3))
* **server:** flag and flag version repositories ([#24](https://github.com/go-feature-flag/studio/issues/24)) ([29c119f](https://github.com/go-feature-flag/studio/commit/29c119fb1bf0eec4147f9b6586af9ee70304ac42))
* **server:** flag evaluation model ([#16](https://github.com/go-feature-flag/studio/issues/16)) ([7463089](https://github.com/go-feature-flag/studio/commit/74630891a9ad3efc4b632c896d9c878501e709b4))
* **server:** flag model and validation ([#15](https://github.com/go-feature-flag/studio/issues/15)) ([24578ba](https://github.com/go-feature-flag/studio/commit/24578ba2937d9fc4794e81a6ca791c21d0bd3660))
* **server:** flag service ([#32](https://github.com/go-feature-flag/studio/issues/32)) ([994835b](https://github.com/go-feature-flag/studio/commit/994835bbd49ccb2ecd17a8bf6b43bb33b5de0fbe))
* **server:** flagset handler ([#42](https://github.com/go-feature-flag/studio/issues/42)) ([2b350a1](https://github.com/go-feature-flag/studio/commit/2b350a163b7e112f1afa039261abcb75f682e89f))
* **server:** flagset repository ([#23](https://github.com/go-feature-flag/studio/issues/23)) ([81507fc](https://github.com/go-feature-flag/studio/commit/81507fc3edcf76a0ebae350ae4926bb4a4838e60))
* **server:** flagset service ([#31](https://github.com/go-feature-flag/studio/issues/31)) ([5a500d3](https://github.com/go-feature-flag/studio/commit/5a500d3b77085e90f222ac8684a16ceabf70c342))
* **server:** flagset, version and audit models ([#14](https://github.com/go-feature-flag/studio/issues/14)) ([87e5b89](https://github.com/go-feature-flag/studio/commit/87e5b89092dcb7cde6e7cfc4b3db393608bf643b))
* **server:** handler helpers and UI config handler ([#37](https://github.com/go-feature-flag/studio/issues/37)) ([e787274](https://github.com/go-feature-flag/studio/commit/e787274f0020d30d924169720b5ac2f8dd515dcd))
* **server:** HTTP server and routes ([#45](https://github.com/go-feature-flag/studio/issues/45)) ([8862e6b](https://github.com/go-feature-flag/studio/commit/8862e6b0ec61f8ec61db68012a9b2f2f118230a8))
* **server:** initial database schema ([#18](https://github.com/go-feature-flag/studio/issues/18)) ([bca298c](https://github.com/go-feature-flag/studio/commit/bca298ce4f3a6973385a522d146b3c7bf5be2191))
* **server:** logger and telemetry middleware ([#35](https://github.com/go-feature-flag/studio/issues/35)) ([e7e27fe](https://github.com/go-feature-flag/studio/commit/e7e27fe9a02fb60a28fe91ba0d1c8790d2312e94))
* **server:** main entrypoint and swagger docs ([#47](https://github.com/go-feature-flag/studio/issues/47)) ([75b4a20](https://github.com/go-feature-flag/studio/commit/75b4a204e95eac4d3f8c56d8effc56abf3e76fb2))
* **server:** onboarding handler ([#38](https://github.com/go-feature-flag/studio/issues/38)) ([ea16459](https://github.com/go-feature-flag/studio/commit/ea1645999b952eb1ca2b6d4ca096d26105a64383))
* **server:** onboarding service ([#29](https://github.com/go-feature-flag/studio/issues/29)) ([3420169](https://github.com/go-feature-flag/studio/commit/3420169a1f86ab22d04f6ec25137044225f8f33c))
* **server:** RBAC middleware ([#36](https://github.com/go-feature-flag/studio/issues/36)) ([4320b86](https://github.com/go-feature-flag/studio/commit/4320b868cea5283028250a8001ce4083738a0eb5))
* **server:** SQL query builder ([#17](https://github.com/go-feature-flag/studio/issues/17)) ([64f3f8a](https://github.com/go-feature-flag/studio/commit/64f3f8a8b3971fa2492480b01dfcccb3cfea7a34))
* **server:** team handler ([#41](https://github.com/go-feature-flag/studio/issues/41)) ([1861753](https://github.com/go-feature-flag/studio/commit/186175310f5be1236c01395b69bc4880a7660b0c))
* **server:** team repository ([#21](https://github.com/go-feature-flag/studio/issues/21)) ([aab395a](https://github.com/go-feature-flag/studio/commit/aab395a7eb48de7c8b075157be841e1b0bc40b2c))
* **server:** team service ([#26](https://github.com/go-feature-flag/studio/issues/26)) ([022f162](https://github.com/go-feature-flag/studio/commit/022f162e6c6c066b2e0c19f06d098842e3f181aa))
* **server:** team/company roles and user models ([#13](https://github.com/go-feature-flag/studio/issues/13)) ([17f82a2](https://github.com/go-feature-flag/studio/commit/17f82a23e271849064dad8b8d88e9edf19ed6010))
* **server:** team/company roles and user models ([#53](https://github.com/go-feature-flag/studio/issues/53)) ([9454057](https://github.com/go-feature-flag/studio/commit/945405710f268706bfbb6e94b67d0e2c611a6a9e))
* **server:** version handler ([#44](https://github.com/go-feature-flag/studio/issues/44)) ([d6e4b22](https://github.com/go-feature-flag/studio/commit/d6e4b22405843a7b98b686c3fde07ac1421bae72))
* **server:** version service ([#33](https://github.com/go-feature-flag/studio/issues/33)) ([6731eae](https://github.com/go-feature-flag/studio/commit/6731eaeb9b810a1372d1d72e2e802e6ebc3b81d4))
* **webui:** add a team dashboard home page and a Home sidebar link ([#82](https://github.com/go-feature-flag/studio/issues/82)) ([042916e](https://github.com/go-feature-flag/studio/commit/042916e5bf44ad122b617be51a1476c7d6efeb5a))
* **webui:** add PageHeader, EmptyState, CopyButton and CodeChip to the design system ([#71](https://github.com/go-feature-flag/studio/issues/71)) ([c7c352e](https://github.com/go-feature-flag/studio/commit/c7c352e4449c3906f72d2721e328ef70b58b1c75))
* **webui:** add sidebar branding and a quick "Create flag" entry ([#65](https://github.com/go-feature-flag/studio/issues/65)) ([43fdb02](https://github.com/go-feature-flag/studio/commit/43fdb0276c0a4a9995955248bd0baa276eb37571))
* **webui:** add success/warning/info tokens and a text-2xs size ([#68](https://github.com/go-feature-flag/studio/issues/68)) ([f4ac97d](https://github.com/go-feature-flag/studio/commit/f4ac97d85d932da317a16d22a3f6d5d325c20782))
* **webui:** add the GO Feature Flag badge logo ([#64](https://github.com/go-feature-flag/studio/issues/64)) ([9b1fcd0](https://github.com/go-feature-flag/studio/commit/9b1fcd07d91c09892125c3b9c5f82ef767c34470))
* **webui:** add the Studio web UI ([#61](https://github.com/go-feature-flag/studio/issues/61)) ([70614b0](https://github.com/go-feature-flag/studio/commit/70614b0c9c082368b4c3156096427996be3904d6))
* **webui:** autocomplete flag names in the home page Jump box ([#84](https://github.com/go-feature-flag/studio/issues/84)) ([38b51ce](https://github.com/go-feature-flag/studio/commit/38b51ced7c4b03db822d661a14588ce24a9d539e))
* **webui:** link the sidebar logo to the home page ([#94](https://github.com/go-feature-flag/studio/issues/94)) ([df6a651](https://github.com/go-feature-flag/studio/commit/df6a6514b85ff91bf2f461a2e6f0fcaf34be1c71))
* **webui:** open flagset settings on the General tab ([#67](https://github.com/go-feature-flag/studio/issues/67)) ([a0a33c9](https://github.com/go-feature-flag/studio/commit/a0a33c9fe802fc8b5a204d83cd1bbc644fd32e00))
* **webui:** prefill flagest during flag creation ([#96](https://github.com/go-feature-flag/studio/issues/96)) ([fd4e8bd](https://github.com/go-feature-flag/studio/commit/fd4e8bd073d27a37fb928de8d7ebf0f1270f15b7))
* **webui:** preserve evaluation context across tab switches ([#101](https://github.com/go-feature-flag/studio/issues/101)) ([d3c7701](https://github.com/go-feature-flag/studio/commit/d3c77014f95a5c7f040978119319cab90b427bee))
* **webui:** remove the empty top bar and sidebar header ([#63](https://github.com/go-feature-flag/studio/issues/63)) ([39736f0](https://github.com/go-feature-flag/studio/commit/39736f040e09137422e64e1eca0a61d6c8f0c902))
* **webui:** rework the flagset settings page ([#85](https://github.com/go-feature-flag/studio/issues/85)) ([b42cd1e](https://github.com/go-feature-flag/studio/commit/b42cd1ed1650468460f39dfe67c3e1c0a2336da8))
* **webui:** show targeting rules as compact, expandable rows ([#100](https://github.com/go-feature-flag/studio/issues/100)) ([6c86c8a](https://github.com/go-feature-flag/studio/commit/6c86c8a5c3aa7934f0fd3a1b14f9e6a1b30bef16))
* **webui:** switch fonts to Poppins and JetBrains Mono ([#87](https://github.com/go-feature-flag/studio/issues/87)) ([e8d0e4f](https://github.com/go-feature-flag/studio/commit/e8d0e4fe81a3c13a91b89739842589b73ddd79d8))
* **webui:** turn a targeting rule on or off ([#93](https://github.com/go-feature-flag/studio/issues/93)) ([b48f021](https://github.com/go-feature-flag/studio/commit/b48f0210eac879efd626fe0e468c56a0532bdec8))
* **webui:** use side-nav tabs on the team settings page ([#83](https://github.com/go-feature-flag/studio/issues/83)) ([bc49cae](https://github.com/go-feature-flag/studio/commit/bc49cae6b6a756781b55a2f6a48d824203cb5973))


### 🐛 Bug Fixes

* **server:** close span exporter on setup failure and pin CI actions ([98e1dc9](https://github.com/go-feature-flag/studio/commit/98e1dc909e8cb016f4434011f77e5e8c20b8bb5d))
* **server:** read email_verified from /userinfo when the ID token omits it ([#77](https://github.com/go-feature-flag/studio/issues/77)) ([83d6998](https://github.com/go-feature-flag/studio/commit/83d6998c6f239e610e822aad2d8aa1af66ce5393))
* **server:** resolve the P0–P2 follow-ups from TODOS.md ([#60](https://github.com/go-feature-flag/studio/issues/60)) ([6ede301](https://github.com/go-feature-flag/studio/commit/6ede3013f180ebf9aa05cf2a4964079d773dfc94))
* **server:** return 4XX when OIDC subject changed ([#103](https://github.com/go-feature-flag/studio/issues/103)) ([39347f3](https://github.com/go-feature-flag/studio/commit/39347f3968f29a8b72553d79f794d8742cf49649))
* **webui:** don't crash when adding a variation to a JSON flag ([#98](https://github.com/go-feature-flag/studio/issues/98)) ([fe25db4](https://github.com/go-feature-flag/studio/commit/fe25db4dfbe5f1670a1ba2f98022ce72660353b5))
* **webui:** ignore a stored active team the user cannot access ([#88](https://github.com/go-feature-flag/studio/issues/88)) ([696b105](https://github.com/go-feature-flag/studio/commit/696b10568302c9ce0dbce9163f79f1a828c3e991))
* **webui:** improve keyboard access and enforce accessibility checks ([#102](https://github.com/go-feature-flag/studio/issues/102)) ([0e1e0a9](https://github.com/go-feature-flag/studio/commit/0e1e0a954929df54694d110950cd87f9f9807701))
* **webui:** keep flag fields the editor does not manage on save ([#79](https://github.com/go-feature-flag/studio/issues/79)) ([6b07d42](https://github.com/go-feature-flag/studio/commit/6b07d4273004e6296f1af2351c8500565e142620))
* **webui:** load the Outfit and Geist Mono fonts the theme uses ([#86](https://github.com/go-feature-flag/studio/issues/86)) ([e6b9fc4](https://github.com/go-feature-flag/studio/commit/e6b9fc42e53c85d24a33310e05702523c9253750))
* **webui:** stop nesting the revert button inside the history row button ([#69](https://github.com/go-feature-flag/studio/issues/69)) ([251229b](https://github.com/go-feature-flag/studio/commit/251229badf6bff8e4f36105ddf15cf664f264535))
* **webui:** switch teams after deleting the active one ([#78](https://github.com/go-feature-flag/studio/issues/78)) ([cbc1a71](https://github.com/go-feature-flag/studio/commit/cbc1a7116eed4223f645a3c32fed90380b0ea3ba))
* **webui:** use GO Feature Flag examples in company form placeholders ([#90](https://github.com/go-feature-flag/studio/issues/90)) ([ae41114](https://github.com/go-feature-flag/studio/commit/ae41114c88179419e6346b6f72de15bac51111c4))


### 🔧 Chores

* add .gitignore ([157df72](https://github.com/go-feature-flag/studio/commit/157df72e18f96b21d284c64ea427773eca4927e5))
* add GitHub issue templates and fix SECURITY.md template link ([#54](https://github.com/go-feature-flag/studio/issues/54)) ([9c74ade](https://github.com/go-feature-flag/studio/commit/9c74ade4ab39e153c78ac90cf6cd559e0e20e108))
* add GitHub Sponsors funding config ([#52](https://github.com/go-feature-flag/studio/issues/52)) ([5ba14aa](https://github.com/go-feature-flag/studio/commit/5ba14aab912da3bef13ca54bef9f13b2b3df0fc2))
* add make targets to start and stop the local dev stack ([#62](https://github.com/go-feature-flag/studio/issues/62)) ([74708d6](https://github.com/go-feature-flag/studio/commit/74708d6a31c015d470b94b7facf0802926eee01b))
* add pull request template ([864fbf1](https://github.com/go-feature-flag/studio/commit/864fbf194c1631c56f9c8275357284dcd6f1df60))
* add pull request template ([7ed657b](https://github.com/go-feature-flag/studio/commit/7ed657bb34ccdbe9949cbbf463814e7383740ff9))
* adding gitignore ([038caf2](https://github.com/go-feature-flag/studio/commit/038caf271f29127cc99d82ebb51c8cb447afd0db))
* **ci:** bump actions/checkout from 4 to 7 ([#112](https://github.com/go-feature-flag/studio/issues/112)) ([353fa49](https://github.com/go-feature-flag/studio/commit/353fa490152a9cf0cf5a5abb19a34022da67405d))
* **ci:** bump actions/setup-go from 5.6.0 to 7.1.0 ([#114](https://github.com/go-feature-flag/studio/issues/114)) ([38f1044](https://github.com/go-feature-flag/studio/commit/38f10449ce4fb462e913bb357e23358c1bf83611))
* **ci:** bump actions/setup-node from 4 to 7 ([#113](https://github.com/go-feature-flag/studio/issues/113)) ([ecf4ac3](https://github.com/go-feature-flag/studio/commit/ecf4ac31de57dd2f6ac0d4b0df1b5be156b249f3))
* **ci:** bump amannn/action-semantic-pull-request ([#110](https://github.com/go-feature-flag/studio/issues/110)) ([0d75f0b](https://github.com/go-feature-flag/studio/commit/0d75f0b6dafa48ba82bf11938a4a00801632cf8f))
* **ci:** bump codecov/codecov-action from 5 to 7 ([#111](https://github.com/go-feature-flag/studio/issues/111)) ([3f8ea4a](https://github.com/go-feature-flag/studio/commit/3f8ea4a9f952000c6508ce26d413a8cd346f822b))
* **ci:** bump pnpm/action-setup from 4 to 6 ([#115](https://github.com/go-feature-flag/studio/issues/115)) ([b697b7b](https://github.com/go-feature-flag/studio/commit/b697b7bd67676d125da4abf5f71ec37834a72d30))
* configure Dependabot for Go, npm, Actions and Docker ([#107](https://github.com/go-feature-flag/studio/issues/107)) ([872e010](https://github.com/go-feature-flag/studio/commit/872e010ee8a3441b08379dca34af6c5a476d1104))
* **server:** bump keycloak/keycloak in /server/management ([#109](https://github.com/go-feature-flag/studio/issues/109)) ([d40fbd0](https://github.com/go-feature-flag/studio/commit/d40fbd0978b303899ea85345e8e6e475255fcad0))
* **server:** bump the go-minor-and-patch group across 1 directory with 15 updates ([#117](https://github.com/go-feature-flag/studio/issues/117)) ([59c1555](https://github.com/go-feature-flag/studio/commit/59c15552e719ff983f079fbed44a2e3720336668))
* **server:** local dev scripts ([#48](https://github.com/go-feature-flag/studio/issues/48)) ([0fe4576](https://github.com/go-feature-flag/studio/commit/0fe45763e5f272c22f28774d8f44eb01db14eef1))
* **webui:** add stories for page building blocks ([#73](https://github.com/go-feature-flag/studio/issues/73)) ([ae44444](https://github.com/go-feature-flag/studio/commit/ae44444f3681e09c3e54b57e265a0d4402df607a))
* **webui:** add stories for tabs, panels and full pages ([#75](https://github.com/go-feature-flag/studio/issues/75)) ([8b5897a](https://github.com/go-feature-flag/studio/commit/8b5897a6d7e020490cf432e70dd70347c41cd41b))
* **webui:** bump refinedev/node from 18 to 22 in /webui ([#108](https://github.com/go-feature-flag/studio/issues/108)) ([c1f797d](https://github.com/go-feature-flag/studio/commit/c1f797d8b7d21f27af264fd675b2672f7b721d32))
* **webui:** remove unused refine-ui scaffolding and goff.css ([#66](https://github.com/go-feature-flag/studio/issues/66)) ([8b9e45c](https://github.com/go-feature-flag/studio/commit/8b9e45c84c82fa4263da5510467e31dd99267732))


### 📚 Documentation

* add AGENTS.md with project conventions ([#56](https://github.com/go-feature-flag/studio/issues/56)) ([fb2f26c](https://github.com/go-feature-flag/studio/commit/fb2f26ca0b0eae04ec2877be088c10eef2735454))
* add code of conduct from go-feature-flag ([2d336fd](https://github.com/go-feature-flag/studio/commit/2d336fddf94694e6f7e3aed3998014b8e214b7fc))
* add code of conduct from go-feature-flag ([da5d1e9](https://github.com/go-feature-flag/studio/commit/da5d1e9939052147ee65d97f01761fbf606ec0ac))
* add codecov badge to README ([#55](https://github.com/go-feature-flag/studio/issues/55)) ([745879d](https://github.com/go-feature-flag/studio/commit/745879db18c0e48339b29d2aea365e31afcd35d3))
* Add security policy for reporting vulnerabilities ([8c064a8](https://github.com/go-feature-flag/studio/commit/8c064a8026c7658dfacb5d99825d4763cc61a9ef))
* Add security policy for reporting vulnerabilities ([ecd1f87](https://github.com/go-feature-flag/studio/commit/ecd1f8770bbb12f9f5b94144015a53caa27813f7))
* add test-list-first and code review guidance to AGENTS.md ([#121](https://github.com/go-feature-flag/studio/issues/121)) ([c7bf8c7](https://github.com/go-feature-flag/studio/commit/c7bf8c718c959e51236482285801f1c38020fa4b))
* add TODO to update AGENTS.md once Studio works ([#58](https://github.com/go-feature-flag/studio/issues/58)) ([39a386c](https://github.com/go-feature-flag/studio/commit/39a386c2472c593ba9074202b53d9ba1d59c8b59))
* add TODOS.md listing missing repo files ([d5bb4e4](https://github.com/go-feature-flag/studio/commit/d5bb4e4e506b9adfb94b43c05237626ee06163cc))
* add TODOS.md listing missing repo files ([cec9bba](https://github.com/go-feature-flag/studio/commit/cec9bba197bb80112ca000f3dd3d164e05844c6a))
* Refactor README badges to HTML format ([#57](https://github.com/go-feature-flag/studio/issues/57)) ([369dc31](https://github.com/go-feature-flag/studio/commit/369dc318d511ee5419dca55a2a772b75eb19ebbc))
* remove resolved entries from TODOS.md ([#59](https://github.com/go-feature-flag/studio/issues/59)) ([5a63a33](https://github.com/go-feature-flag/studio/commit/5a63a3345cc608fc2b852eb0d0a91d5bf7f05e51))
* Revise README for GO Feature Flag Studio ([3591f1a](https://github.com/go-feature-flag/studio/commit/3591f1a5c69b51b4aabd43e461af8774ad735af8))
* track config loader follow-ups in TODOS.md ([#51](https://github.com/go-feature-flag/studio/issues/51)) ([e00f9f9](https://github.com/go-feature-flag/studio/commit/e00f9f938c2e8ec2de834c2c3147e4928f158a62))


### ⚙️ CI/CD

* Add golangci-lint and root Makefile, run CI through make ([#50](https://github.com/go-feature-flag/studio/issues/50)) ([b89bee9](https://github.com/go-feature-flag/studio/commit/b89bee99e157c2b09a9b2a6c5ea5c392137942c6))
* add semantic PR title lint ([624690e](https://github.com/go-feature-flag/studio/commit/624690efb0a021ce25954f93fe1516b3815b73eb))
* add semantic PR title lint ([28f103a](https://github.com/go-feature-flag/studio/commit/28f103abcc82c0828b15ae1467e49c54c174fa90))
* configure Kodiak automerge and report CI status on every PR ([#104](https://github.com/go-feature-flag/studio/issues/104)) ([67faab6](https://github.com/go-feature-flag/studio/commit/67faab68b076d44c842cae52bf2ff997a2f24705))
* **server:** add Go CI workflow and codecov config ([d2d4623](https://github.com/go-feature-flag/studio/commit/d2d4623eca62f01e7a2743fcef4178f75c7adf03))
* **server:** add Go CI workflow and codecov config ([86f02e3](https://github.com/go-feature-flag/studio/commit/86f02e3394e9c8ec5202ba06ca9feb7176c1cb0d))
