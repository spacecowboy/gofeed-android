# Changelog

## [1.0.0](https://github.com/spacecowboy/gofeed-android/compare/v0.2.7...v1.0.0) (2026-12-16)


### ⚠ BREAKING CHANGES

* upgrade to gofeed v2 ([#110](https://github.com/spacecowboy/gofeed-android/issues/110))

### Features

* upgrade to gofeed v2 ([#110](https://github.com/spacecowboy/gofeed-android/issues/110)) ([a3359dc](https://github.com/spacecowboy/gofeed-android/commit/a3359dccddfb9776deef01a2cde6f721a8ae9c48))


### Bug Fixes

* **deps:** update golang.org/x/mobile digest to 1977704 ([#85](https://github.com/spacecowboy/gofeed-android/issues/85)) ([9d14a0a](https://github.com/spacecowboy/gofeed-android/commit/9d14a0a322e3a943cebadf2337e56177280ca47f))
* **deps:** update module github.com/mmcdole/gofeed/v2 to v2.0.1 ([#111](https://github.com/spacecowboy/gofeed-android/issues/111)) ([92642e5](https://github.com/spacecowboy/gofeed-android/commit/92642e5e0844d3acadc97791ed29687434963390))


### Build System and CI/CD

* update publishing script to handle ipv4 issue ([#104](https://github.com/spacecowboy/gofeed-android/issues/104)) ([8c4e031](https://github.com/spacecowboy/gofeed-android/commit/8c4e03149d6c1bb4b450cea664ea4bcb407def8c))

## [0.2.7](https://github.com/spacecowboy/gofeed-android/compare/v0.2.6...v0.2.7) (2026-10-26)


### Bug Fixes

* fixed parsing of Content in RSS feeds with a description also ([#102](https://github.com/spacecowboy/gofeed-android/issues/102)) ([ffe85d8](https://github.com/spacecowboy/gofeed-android/commit/ffe85d846d2a10e1d7eac318acf768486bc4fa24))

## [0.2.6](https://github.com/spacecowboy/gofeed-android/compare/v0.2.5...v0.2.6) (2026-08-20)


### Bug Fixes

* **deps:** upgrade gofeed to v1.4.2 and fix parsing bugs ([#84](https://github.com/spacecowboy/gofeed-android/issues/84)) ([3c1a58c](https://github.com/spacecowboy/gofeed-android/commit/3c1a58cecccbd5adb089fff31e594231badd26a5))


### Build System and CI/CD

* added final echo to publish script ([#82](https://github.com/spacecowboy/gofeed-android/issues/82)) ([0562326](https://github.com/spacecowboy/gofeed-android/commit/0562326f71d8ac93bb79fb2b348b10d3d54b270d))
* adjust publish pipeline trigger ([#80](https://github.com/spacecowboy/gofeed-android/issues/80)) ([688400f](https://github.com/spacecowboy/gofeed-android/commit/688400f1d89fbf7c6fc674a6a750daf268014e69))

## [0.2.5](https://github.com/spacecowboy/gofeed-android/compare/v0.2.4...v0.2.5) (2026-08-20)


### Bug Fixes

* added workaround for JSON parsing bug ([#76](https://github.com/spacecowboy/gofeed-android/issues/76)) ([16adbf4](https://github.com/spacecowboy/gofeed-android/commit/16adbf44ae71d14b9cbacafa3f90f34b74f766d5))
* **deps:** update golang.org/x/mobile digest to 1769bbc ([#71](https://github.com/spacecowboy/gofeed-android/issues/71)) ([67dded1](https://github.com/spacecowboy/gofeed-android/commit/67dded178ae1ec5ff014da61d1fe9fa36b108dcb))
* **deps:** update golang.org/x/mobile digest to 8e8303b ([#73](https://github.com/spacecowboy/gofeed-android/issues/73)) ([34d887f](https://github.com/spacecowboy/gofeed-android/commit/34d887f605f3900fb4f9f12b31fefa7a74137f18))
* **deps:** update module github.com/stretchr/testify to v1.12.1 ([#77](https://github.com/spacecowboy/gofeed-android/issues/77)) ([75d26a2](https://github.com/spacecowboy/gofeed-android/commit/75d26a29a9def162a6b6419292c7b13fd98cb17a))


### Build System and CI/CD

* add CI step to run go tests ([#78](https://github.com/spacecowboy/gofeed-android/issues/78)) ([c9e884b](https://github.com/spacecowboy/gofeed-android/commit/c9e884b12d93a878be89e4320b127ae27f677804))
* reference all go files in gradle tasks ([#79](https://github.com/spacecowboy/gofeed-android/issues/79)) ([862cae4](https://github.com/spacecowboy/gofeed-android/commit/862cae46d822ad95a12dd5b6334189dcb70629c4))

## [0.2.4](https://github.com/spacecowboy/gofeed-android/compare/v0.2.3...v0.2.4) (2026-08-11)


### Bug Fixes

* clean up dependencies with go mod tidy ([3170e5f](https://github.com/spacecowboy/gofeed-android/commit/3170e5f1bb38ede00d89bdd734049ef2a29facd8))

## [0.2.3](https://github.com/spacecowboy/gofeed-android/compare/v0.2.2...v0.2.3) (2026-08-11)


### Bug Fixes

* **deps:** update golang.org/x/mobile digest to 62cee16 ([#62](https://github.com/spacecowboy/gofeed-android/issues/62)) ([0b322d4](https://github.com/spacecowboy/gofeed-android/commit/0b322d4a762dbd6ed95af23ce7f64afa063877bc))
* **deps:** update golang.org/x/mobile digest to ecb4cd6 ([#57](https://github.com/spacecowboy/gofeed-android/issues/57)) ([5410941](https://github.com/spacecowboy/gofeed-android/commit/5410941fd889da141aedbc922091afb4173abdb2))
* **deps:** update module github.com/mmcdole/gofeed to v1.4.1 ([#67](https://github.com/spacecowboy/gofeed-android/issues/67)) ([feb20c3](https://github.com/spacecowboy/gofeed-android/commit/feb20c34914ce889f9da82d69980bee7e15e429b))

## [0.2.2](https://github.com/spacecowboy/gofeed-android/compare/v0.2.1...v0.2.2) (2026-05-09)


### Bug Fixes

* **deps:** update github.com/mmcdole/gofeed digest to aa3774a ([#33](https://github.com/spacecowboy/gofeed-android/issues/33)) ([2ed46a0](https://github.com/spacecowboy/gofeed-android/commit/2ed46a01726efcd34c61aa0e0573ff639e076ae0))
* **deps:** update golang.org/x/mobile digest to 81488f6 ([#52](https://github.com/spacecowboy/gofeed-android/issues/52)) ([8c1e330](https://github.com/spacecowboy/gofeed-android/commit/8c1e330c89f63fd8d4f6ec868ebbc8e274276bae))
* **deps:** update golang.org/x/mobile digest to b56b379 ([#44](https://github.com/spacecowboy/gofeed-android/issues/44)) ([b69642e](https://github.com/spacecowboy/gofeed-android/commit/b69642e32b11ccba69e08c3a59852809880719b5))
* **deps:** update golang.org/x/mobile digest to d5bb5ec ([#39](https://github.com/spacecowboy/gofeed-android/issues/39)) ([03eeffd](https://github.com/spacecowboy/gofeed-android/commit/03eeffdbb0d0a1c4c5a74a5b9405f428a06eb50b))

## [0.2.1](https://github.com/spacecowboy/gofeed-android/compare/v0.2.0...v0.2.1) (2025-06-02)


### Bug Fixes

* fixed 16kb memory alignment for real ([#35](https://github.com/spacecowboy/gofeed-android/issues/35)) ([209670f](https://github.com/spacecowboy/gofeed-android/commit/209670fbd9bee6577d3b118b96c3cd1edea38c05))

## [0.2.0](https://github.com/spacecowboy/gofeed-android/compare/v0.1.4...v0.2.0) (2025-05-29)


### Features

* compile with 16KB alignment to support Android 15 and above ([#34](https://github.com/spacecowboy/gofeed-android/issues/34)) ([65b5f8a](https://github.com/spacecowboy/gofeed-android/commit/65b5f8a7d9aae2a63c69af74e4c35c78f83d3956))


### Bug Fixes

* **deps:** update golang.org/x/mobile digest to 78cd7a3 ([#30](https://github.com/spacecowboy/gofeed-android/issues/30)) ([4ca704d](https://github.com/spacecowboy/gofeed-android/commit/4ca704db174bd1613902c1f30a9a7dd5504ea07a))
* **deps:** update golang.org/x/mobile digest to 978277e ([#27](https://github.com/spacecowboy/gofeed-android/issues/27)) ([04bf14b](https://github.com/spacecowboy/gofeed-android/commit/04bf14b6e4b08bfcfddc6ddb0837a92473f812af))
* **deps:** update golang.org/x/mobile digest to a1d9079 ([#31](https://github.com/spacecowboy/gofeed-android/issues/31)) ([544b52e](https://github.com/spacecowboy/gofeed-android/commit/544b52e4de25f313dcbf84668724fce69efaeca4))

## [0.1.4](https://github.com/spacecowboy/gofeed-android/compare/v0.1.3...v0.1.4) (2025-03-06)


### Bug Fixes

* **deps:** update golang.org/x/mobile digest to 3a7bc9f ([#24](https://github.com/spacecowboy/gofeed-android/issues/24)) ([932e2ea](https://github.com/spacecowboy/gofeed-android/commit/932e2ea60574812cbecc106a6aa214e5dd08796a))

## [0.1.3](https://github.com/spacecowboy/gofeed-android/compare/v0.1.2...v0.1.3) (2025-02-23)


### Bug Fixes

* stop depending on fork of gofeed ([#9](https://github.com/spacecowboy/gofeed-android/issues/9)) ([4d1d8a6](https://github.com/spacecowboy/gofeed-android/commit/4d1d8a605c79e08c463189dd120035647a52b876))
* upgraded to go 1.23 ([#17](https://github.com/spacecowboy/gofeed-android/issues/17)) ([e5ee7c4](https://github.com/spacecowboy/gofeed-android/commit/e5ee7c41b75c2b0e688f2bbe1013c28a223ff77d))
